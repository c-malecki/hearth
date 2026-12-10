package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"hearth/internal/auth"
	"hearth/internal/domain"
	"hearth/internal/store"
)

// The dashboard is for admins. An admin signs in with their passphrase; the browser then keeps a
// session token (a cookie) that lasts SessionLife from its last use. Changing the house's
// structure (places, layouts, people, devices) needs such a session; the API checks it.

const (
	// SessionLife is how long a dashboard session lasts after its last use.
	SessionLife = 30 * 24 * time.Hour
	touchEvery  = time.Hour // a session's last use is recorded at most this often
	maxTries    = 5         // wrong passphrases in a row before a person is locked out
	lockout     = time.Minute
)

var (
	// ErrSignIn means the dashboard needs an admin signed in.
	ErrSignIn = errors.New("sign in to the dashboard first")
	// ErrNotAdmin means someone who isn't an admin asked to change the house's structure.
	ErrNotAdmin = errors.New("only an admin can change the house's structure, from the dashboard")
	// ErrNotAdult means a kid asked for a change only adults may make.
	ErrNotAdult = errors.New("only a grown-up can change this")
	// ErrBadPassphrase means a sign-in had the wrong person or passphrase.
	ErrBadPassphrase = errors.New("that passphrase isn't right")
	// ErrTooManyTries means a person is locked out for a minute after wrong passphrases.
	ErrTooManyTries = errors.New("too many wrong tries: wait a minute and try again")
)

// tries counts wrong passphrases per person, in memory (a restart forgets them, which is fine
// for a home server: the lockout only slows guessing down).
type tries struct {
	mu    sync.Mutex
	fails map[domain.ID]int
	until map[domain.ID]time.Time
}

func newTries() *tries {
	return &tries{fails: map[domain.ID]int{}, until: map[domain.ID]time.Time{}}
}

func (t *tries) locked(id domain.ID, now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return now.Before(t.until[id])
}

func (t *tries) fail(id domain.ID, now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.fails[id]++
	if t.fails[id] >= maxTries {
		t.fails[id] = 0
		t.until[id] = now.Add(lockout)
	}
}

func (t *tries) reset(id domain.ID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.fails, id)
	delete(t.until, id)
}

// hashPassphrase checks a passphrase's length and hashes it (slowly, so outside transactions).
func hashPassphrase(pass string) (string, error) {
	if msg := auth.CheckLength(pass); msg != "" {
		return "", domain.Invalid("passphrase", msg)
	}
	return auth.Hash(pass)
}

// SetupNeeded reports whether nobody can sign in to the dashboard yet.
func (a *App) SetupNeeded(ctx context.Context) (bool, error) {
	var n int
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		n, err = tx.CountAdmins(true)
		return err
	})
	return n == 0, err
}

// Setup makes the first admin of a new household and signs them in. It only works while nobody
// can sign in yet; the API also only allows it from the computer Hearth runs on. When someone of
// that name exists (a household from before admins), they become the admin.
func (a *App) Setup(ctx context.Context, name, color, pass string) (string, domain.Person, error) {
	hash, err := hashPassphrase(pass)
	if err != nil {
		return "", domain.Person{}, err
	}
	var p domain.Person
	var token string
	err = a.write(ctx, domain.Actor{}, func(tx *store.Tx) error {
		n, err := tx.CountAdmins(true)
		if err != nil {
			return err
		}
		if n > 0 {
			return domain.Conflict("Hearth is already set up: sign in instead")
		}
		if p, err = a.promote(tx, name, color); err != nil {
			return err
		}
		tx.ActAs(domain.Actor{PersonID: p.ID})
		if err := tx.SetPassHash(p.ID, hash); err != nil {
			return err
		}
		if token, err = a.newSession(tx, p.ID); err != nil {
			return err
		}
		p.HasPassphrase = true
		_, err = tx.Log("admin.setup", "Set up Hearth with "+p.Name+" as admin", []domain.Ref{domain.RefOf("person", p.ID)}, nil)
		return err
	})
	return token, p, err
}

// MakeAdmin makes the person called name an admin with this passphrase, adding them as an adult if
// there's nobody of that name, and ends their other sessions. It's the command line's way in
// (`hearth admin`), for a forgotten passphrase or a server set up without a browser.
func (a *App) MakeAdmin(ctx context.Context, name, pass string) (domain.Person, error) {
	hash, err := hashPassphrase(pass)
	if err != nil {
		return domain.Person{}, err
	}
	var p domain.Person
	err = a.write(ctx, domain.Actor{}, func(tx *store.Tx) error {
		if p, err = a.promote(tx, name, ""); err != nil {
			return err
		}
		if err := tx.SetPassHash(p.ID, hash); err != nil {
			return err
		}
		if err := tx.DeleteSessions(p.ID, ""); err != nil {
			return err
		}
		p.HasPassphrase = true
		_, err = tx.Log("admin.passphrase", "Made "+p.Name+" an admin from the command line",
			[]domain.Ref{domain.RefOf("person", p.ID)}, nil)
		return err
	})
	return p, err
}

// promote finds the person called name and makes them an admin, or adds them as an adult admin.
func (a *App) promote(tx *store.Tx, name, color string) (domain.Person, error) {
	p, err := tx.PersonNamed(name)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		all, err := tx.People()
		if err != nil {
			return p, err
		}
		if color == "" {
			color = "#d97706"
		}
		p = domain.Person{Name: name, Role: domain.Adult, Color: color, Sort: len(all)}
	case err != nil:
		return p, err
	}
	p.Admin = true
	if err := p.Clean(); err != nil {
		return p, err
	}
	return p, tx.SavePerson(&p)
}

// SignIn checks an admin's passphrase and starts a dashboard session, returning its token.
func (a *App) SignIn(ctx context.Context, id domain.ID, pass string) (string, domain.Person, error) {
	now := a.now()
	if a.tries.locked(id, now) {
		return "", domain.Person{}, ErrTooManyTries
	}
	var p domain.Person
	var hash string
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		if p, err = tx.Person(id); err != nil {
			return err
		}
		hash, err = tx.PassHash(id)
		return err
	})
	if errors.Is(err, domain.ErrNotFound) {
		return "", p, ErrBadPassphrase
	}
	if err != nil {
		return "", p, err
	}
	if !p.Admin || hash == "" || !auth.Check(hash, pass) {
		a.tries.fail(id, now)
		return "", domain.Person{}, ErrBadPassphrase
	}
	a.tries.reset(id)
	var token string
	err = a.write(ctx, domain.Actor{PersonID: id}, func(tx *store.Tx) (err error) {
		if token, err = a.newSession(tx, id); err != nil {
			return err
		}
		_, err = tx.Log("admin.signin", p.Name+" signed in to the dashboard", []domain.Ref{domain.RefOf("person", id)}, nil)
		return err
	})
	return token, p, err
}

func (a *App) newSession(tx *store.Tx, id domain.ID) (string, error) {
	token, hash, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	now := tx.Now()
	if err := tx.DeleteExpiredSessions(); err != nil {
		return "", err
	}
	return token, tx.AddSession(store.Session{TokenHash: hash, PersonID: id, CreatedAt: now, LastUsedAt: now,
		ExpiresAt: now.Add(SessionLife)})
}

// SessionPerson is the admin a session token belongs to, or ErrSignIn when the token is unknown,
// ran out, or its person isn't an admin any more.
func (a *App) SessionPerson(ctx context.Context, token string) (domain.Person, error) {
	var p domain.Person
	if token == "" {
		return p, ErrSignIn
	}
	hash := auth.TokenHash(token)
	var s store.Session
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		if s, err = tx.Session(hash); err != nil {
			return err
		}
		p, err = tx.Person(s.PersonID)
		return err
	})
	now := a.now().UTC()
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return p, ErrSignIn
	case err != nil:
		return p, err
	case !now.Before(s.ExpiresAt) || !p.Admin:
		return domain.Person{}, ErrSignIn
	}
	if now.Sub(s.LastUsedAt) >= touchEvery {
		err := a.write(ctx, domain.Actor{PersonID: p.ID}, func(tx *store.Tx) error {
			return tx.TouchSession(hash, now, now.Add(SessionLife))
		})
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return p, err
		}
	}
	return p, nil
}

// SignOut ends the session with this token (nothing happens for an unknown one).
func (a *App) SignOut(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	hash := auth.TokenHash(token)
	return a.write(ctx, domain.Actor{}, func(tx *store.Tx) error {
		s, err := tx.Session(hash)
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		p, err := tx.Person(s.PersonID)
		if err != nil {
			return err
		}
		tx.ActAs(domain.Actor{PersonID: p.ID})
		if err := tx.DeleteSession(hash); err != nil {
			return err
		}
		_, err = tx.Log("admin.signout", p.Name+" signed out of the dashboard", []domain.Ref{domain.RefOf("person", p.ID)}, nil)
		return err
	})
}

// SetPassphrase sets an admin's passphrase and ends their other sessions. keepToken is the
// caller's own session, which stays signed in when they change their own passphrase.
func (a *App) SetPassphrase(ctx context.Context, who domain.Actor, id domain.ID, pass, keepToken string) error {
	hash, err := hashPassphrase(pass)
	if err != nil {
		return err
	}
	return a.write(ctx, who, func(tx *store.Tx) error {
		p, err := tx.Person(id)
		if err != nil {
			return err
		}
		if !p.Admin {
			return domain.Invalid("passphrase", "make "+p.Name+" an admin first")
		}
		if err := tx.SetPassHash(id, hash); err != nil {
			return err
		}
		keep := ""
		if id == who.PersonID && keepToken != "" {
			keep = auth.TokenHash(keepToken)
		}
		if err := tx.DeleteSessions(id, keep); err != nil {
			return err
		}
		summary := "Set " + p.Name + "'s passphrase"
		if id == who.PersonID {
			summary = p.Name + " changed their passphrase"
		}
		_, err = tx.Log("admin.passphrase", summary, []domain.Ref{domain.RefOf("person", id)}, nil)
		return err
	})
}
