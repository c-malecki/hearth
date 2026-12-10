# Hearth brainstorm (the giant draft, round 9, kept as is)

> As of 2026-12-09, every budget idea in here is **out of scope for now**.

> **What this is:** the living brainstorm. Ideas keep landing here sorted into categories. Later we
> boil it down to a final draft. Nothing here is decided unless it's in **Decisions**.
> **Legend:** ★ = your idea · unmarked = my suggestion or a riff on yours · ⚙ = needs hardware ·
> 🛒 = needs parts you may not have · 🧠 = needs AI
> "Hearth" is a placeholder name.

## Decisions so far

| Topic | Decision |
|---|---|
| Purpose | **Automate and augment our household's life** with AI, software and hardware. The value is in **personal fit**: build what works *for us* first. ★ |
| Priority | **Guidance and augmentation features first** (lights, sounds, voice, remote help), not visual polish such as font sizes. ★ |
| Where it lives | New separate project, same stack as budget (Go + Vue 3/TS/Naive UI), **SQLite**. Budget plugs in later. |
| The brain | **An always-on home PC/server.** Phones/PCs and ESP32 nodes are satellites. |
| People | **Adult and kid profiles with different interfaces**, tailored to each real person later. ★ |
| You | Get a **separate master control**: complexity is welcome. ★ |
| Physical pilot | **The kitchen area:** pantry / cat food spot, kitchen cabinets, and the **hutch (also the pet pantry)**. ★ |
| Marker style | **A jewel per drawer/door** leads the design. ★ |
| Kids' handheld | *Leaning:* a **minimal "quest phone"** (e.g. inside the two old toy cell phones) that only gives directions. Form not final. ★ |
| Escalation | **Every rung can be switched on or off** (phone ring, room-speaker call-out, talking cabinet, parent notice), and its delay changed. ★ |
| Trust | **Points count right away. Claiming a reward always needs a parent's OK.** ★ |
| Kitchen | **Dinners only.** **Plan fresh each week** with suggestions (no fixed rotation). Recipes are **typed in**, with **optional source links and photos**. ★ |
| House | ★ Basement, main floor, upstairs, garage, shed/yard, and the car (in the garage or outside). |
| Inventory reach | ★ The kitchen pilot first, then **household supplies, kids' belongings, garage/tools, seasonal storage** (order to be decided). |
| Rewards | ★ **Adults earn stars and levels too**, and everyone fills a **family jar**. **Stars stay separate from money.** |
| Process | Workshop between the two of us first, then a feedback kit for your wife and kids. ★ |

## Parts and materials on hand

| Have | Unknown / don't have |
|---|---|
| ESP32 + STM32 dev boards, SPI screens (one touch), **many small monochrome OLEDs**, addressable LEDs, microSD modules, sensors, general electronics | NFC/RFID readers 🛒 |
| **Piezo buzzers** | Servos/solenoids, load cells 🛒 (not confirmed) |
| **Lots of salvaged toy speakers + I2S amp modules** | I2S microphones (e.g. INMP441) 🛒 |
| **A few switches** | Small LiPo cells + charger boards (TP4056-type), vibration motors 🛒? |
| **Old toy shells (incl. 2 toy cell phones), project boxes, assorted materials** | 3D printer (not mentioned) |

---

## A. Purpose and the business angle

- ★ The real value is **personalized systems**. Software, hardware and AI shaped around one
  family's home, routines and people.
- ★ This could become a **special kind of business/consultancy**: custom household augmentation.
  *For now:* build for us, and take notes on what generalizes.
- **Design rule that serves both:** split **engine** (generic) from **household config** (our rooms,
  people, scripts, sounds, voices). Personalizing means config + scripts, never a fork.
- Things to capture while building (a future playbook): house survey → floor plan → node placement
  → LED mapping → people profiles → first quests; a standard hardware kit list; install photos; what
  took longest.
- The most productizable pieces: the **Hearth node** (B1), the **signal language** (B3) and the
  **quest phone** (B7).

## B. Fusing the real world with the digital, deep dive ⚙

### B1. The node family (built from parts you have)

| Node | Build | Job |
|---|---|---|
| **Marker node** (the workhorse) | ESP32 + a chain of LED jewels + piezo buzzer (+ optional switch/touch pad) | Points at drawers and doors. One ESP32 can drive **several chains** (separate data pins), so **one node per cluster** (kitchen cabinets, hutch). |
| **Voice node** | ESP32 + **I2S amp + salvaged toy speaker** (+ microSD sound library) | Speaks and plays sounds in a room or *from a cabinet itself*. Can share a board with a marker node. |
| **Quest phone** (handheld) | ESP32 + **small monochrome OLED** + toy speaker + I2S amp + 2–3 buttons + LED, inside a **toy phone shell**, battery 🛒 | A kid's personal guide: shows and speaks only the current direction (B7). |
| **Phone dock** | USB-powered cradle (+ optional LED/speaker) | Charges the quest phone. Docked, the phone acts as a room buddy (B7). |
| **Terminal node** | ESP32 (S3 if available) + SPI touch screen | Kitchen screen: Today, cooking steps, quests. |
| **Tag node** | ESP32 + monochrome OLED | A live label on a bin or container. |
| **Listening node** 🛒 | Voice node + I2S mic | Push-to-talk "where is…?" later. Until then, voice input comes from phones. |

- Toy speakers (usually small 8 Ω) work fine with typical I2S amps at low gain. Plenty for chimes,
  fanfares and short spoken lines.
- **Fixed nodes use wired USB power.** Wi-Fi listening drains batteries in days. The quest phone is
  the one exception: it sleeps until a button is pressed or it's docked (B7).

### B2. Jewel markers (lead style) ★

- **One small addressable LED per drawer/door**, daisy-chained (3 thin wires: power, ground, data)
  in physical order along the furniture. The mapping wizard sorts out which LED is which
  compartment.
- **Ways to mount them** (looks matter for the household approval test):
  - **face-mounted** with a small diffuser dome next to the pull (most visible, needs a small hole
    or adhesive);
  - **hidden in the gap** between doors, so the glow spills out of the gap (invisible when off);
  - **inside edge**, glowing through a thin door edge or into the cabinet when it's open.
- **Shelves (pantry) with jewels:** one jewel per shelf, or per shelf zone (left/center/right), at
  the shelf edge. Shelf strips stay an option later for "right here" precision.
- **Long kitchen runs:** jewels a meter or so apart are fine. Very long gaps may need a small
  signal buffer. Wires route inside the cabinets.
- Other placements kept for later: under-cabinet task lighting that doubles as markers, doorway
  beacons, inside lighting.

### B3. The household signal language

One consistent vocabulary across every node and the quest phones, taught to the family. It could
even be a quest: "learn the colors".

| Signal | Meaning |
|---|---|
| **Person color** (each kid/adult has one) | "This is for *you*" |
| Dim steady glow | Something here for one of your quests, later |
| **Slow breathe** | Your **current step** is here |
| **Fast flash** | Find-it ping ("over here!") |
| Sweep/chase along a chain | "This way", toward the target |
| Green burst/sparkle | Success: found it, done |
| Amber | Needs attention: low stock, reminder |
| Red | Alarm: freezer open, water leak |
| Draining bar | A timer counting down |

- **Sounds:** short chirp = attention; each person's **signature motif** (also their quest-phone
  ringtone); success fanfare; "warmer" beeps; a soft "uh-oh", never a harsh buzz.
- **Priority when signals compete** on one jewel: alarm > find-it ping > current step > waiting
  glow > ambient. Two kids' colors on one jewel alternate.
- **House rules:** quiet hours (light only), brightness caps, everything times out on its own.

### B4. Flash and beep, and talking cabinets

- ★ **"Flash and beep" on any container from the master console**, so a child can find it.
- **Escalation ladder** (manual or automatic): glow → breathe → flash → flash + beep → **the
  cabinet talks** → notify a parent.
- **Talking cabinets:** with a voice node close by, the cabinet calls out *"Over here! Bottom-left
  door!"* The sound comes from where the item is.
- **Announcements:** type text on the console → spoken on chosen voice nodes and/or quest phones.
- "Where is the cat food?" → answered on the asker's device, and then the target jewel breathes and
  chirps.

### B5. Closing the loop: inputs (with parts on hand)

- **Capacitive touch pads (no parts needed):** ESP32 touch pins + copper tape behind a label =
  a button. Touch the glowing jewel = "found it".
- **Door/drawer switches** (your few switches; reed switches cost pennies 🛒) on key doors: opening
  the right one completes the step on its own and confirms the marker worked.
- **A button on every node:** short press = "got it", long press = **Help**.
- **Chore-spot buttons:** a big button by the cat bowl = "fed the cat".
- **The quest phone as identity:** when a kid's phone is near (B7), the house knows *which* kid
  touched the pad or opened the door. That replaces NFC cards.
- 🛒 Later: load-cell bins (low stock), temperature probes.

### B6. Ambient status in the house

- **A family health bar:** an LED strip in a shared spot shows each kid's progress for the day.
- **Visual timers:** a draining LED bar for tidy-up, dinner countdown, cooking timers.
- **Live labels** on bins (tag nodes): contents, count, next expiry.
- **Theme sounds:** quest complete = that person's fanfare.

### B7. The quest phone (kids' handheld) ★

**Idea:** a minimal device like a small cell phone that **only gives directions**. Built into the
two old toy cell phones, or something you make.

- **What it shows:** one step at a time on a small monochrome OLED. A big icon or arrow, a few
  words, and the path ("Kitchen › Hutch › Bottom-left door"). It **speaks** the step through a toy
  speaker. The phone's LED glows in the kid's person color.
- **Buttons (2–3):** **Done** · **Repeat** (say it again) · long press = **Help** (remote assist to
  your console).
- **Ring:** a new quest or a parent message plays the kid's signature ringtone. The console can
  also **ring the phone** to find the phone itself.
- **Canned replies instead of a microphone:** "OK!", "On my way", "Help", "Done". It works like a
  walkie-talkie with no mic. 🛒 A mic could come later.
- **Points and rewards:** a small progress bar toward the reward they're working for, and a fanfare
  when they finish.
- **Docked vs. in hand:**
  - **In the dock** (wall-powered): it's the **room buddy**. Always on, it announces new quests and
    charges.
  - **Picked up:** quest mode, on battery, awake while a quest is active and asleep otherwise
    (wakes on a button press).
  - Putting it back in the dock is the "quest complete, report back" ritual.
- **Power** 🛒: a small LiPo + a charger board + dock contacts or USB. A dock can be very simple.
- **Proximity, the fusion upgrade:**
  - fixed nodes and phones can sense each other's Bluetooth (BLE) signal strength;
  - **the cabinet wakes up as the kid approaches**: the jewel starts breathing in their color when
    their phone gets near;
  - **hot/cold mode**: the phone beeps faster as it gets closer to the target cabinet;
  - **identity**: the house knows which kid is at the cabinet, so points go to the right child;
  - room-level accuracy is realistic, drawer-level is not, which is why the jewels do the final
    pointing.
- **Simpler alternative kept on file:** a retired real smartphone running the kid shell full-screen
  (it already has a screen, speaker, battery and mic). It's less personal, less fun and less
  "ours", but quick to try.

### B8. Real-world rewards

- Reward chest with a locking latch 🛒: unlocks after a parent approves a finished questline.
- Simpler version with parts you have: the chest **lights up and plays a fanfare** when its reward
  is earned. The parent opens it.
- ★ Reward types: personal items, toys, trips, outings.
- ★ **Claiming a reward always needs a parent's OK.** Points themselves count right away.

### B9. Node firmware ↔ hub contract ("dumb nodes, smart hub")

- **Nodes know primitives only:**
  - named **segments** (a jewel or a range);
  - `pattern(segment, pattern, color, priority, timeout)`;
  - `tone(sequence)`;
  - `play(clip)`;
  - `show(text/icon)` (phones and tags);
  - **input events** published (button, touch, switch, nearby phone).
- Animations are **rendered on the node**. The hub sends *states*, not frames.
- **The hub owns all meaning:** jewel ↔ compartment, person colors, priorities, quiet hours. Config
  is pushed to the node when it boots.
- **Speech:** the hub generates phrases with local text-to-speech (e.g. Piper) → the node fetches
  and plays them. Common phrases are cached on microSD. Each kid's phone can have its own character
  voice.
- **Setup:** a new node blinks its ID. In the LED mapping wizard you tap a compartment on the
  console while the node steps through its jewels, and press the node button on the right one.
- **Health:** heartbeat, signal, battery (phones), over-the-air updates, all in the device lab.
- **Hub down:** nodes go dark (one dim status pixel) and queue presses.
- **Firmware path:** ESPHome to prove the hardware fast, or **custom firmware** from day one
  (implements the signal language precisely, and is the reusable piece for a business).

### B10. Simulation first

- The console's **virtual nodes and virtual quest phones** render the exact same patterns, screens
  and sounds. The signal language and quest flows can be designed and tested before any wiring.

### B11. Kitchen pilot ★

| Cluster | Hardware | What it proves |
|---|---|---|
| **Hutch / pet pantry** | Marker node + jewels on its drawers/doors + buzzer | The canonical demo: *"Where is the cat food?"* → the right door breathes and chirps. |
| **Kitchen cabinets** | Marker node (one or two chains) + jewel per door/drawer + **voice node** (toy speaker) | Pointing across a whole room, talking cabinets, kitchen announcements. |
| **Pantry** | Jewel per shelf (or shelf zone), on the kitchen node if it's close | Food lookups, low-stock amber. |
| *Then* | A quest phone for one kid | A full quest end to end: ring → directions → jewel → Done → fanfare → reward progress. |

- Pilot quests to imagine: *Feed the cat* (hutch), *Put away groceries* (pantry + cabinets),
  *Set the table* (cabinets + drawers), *Find the band-aids* (remote assist demo).

## C. The master control console (yours) ★

- **Live house map:** every node and phone and its state (online, lit, door open, battery), each
  person's active quest and step, the event stream.
- **Direct controls:** ★ flash and beep, light a compartment, play a sound, **speak through any
  voice node or quest phone**, ring a phone.
- **Game Master powers:** bonus points, hints, skip/advance a step, unlock or light the reward
  chest, push a quest to someone's phone.
- **Remote assist loop:** kid long-presses **Help** → your console/phone pings with the stuck step
  → you tap **Show them** → their jewel flashes, the cabinet talks, their phone says where.
- **Scenes and automations:** triggers (time, sensor, quest event, Ask, phone nearby) → conditions
  → actions (light, beep, speak, create quest, notify). Household-aware: "every cabinet holding
  band-aids", not "LED 37".
- **Device lab:** register nodes, LED mapping wizard, test patterns, logs, firmware pushes.
- **Simulation mode** (B10). **Power-user views:** raw event log, data browser, query box.

## D. Guidance and augmentation (accessibility, not UI polish) ★

- **Every message can go through any channel:** text, picture, voice, light, sound, vibration. Each
  **profile picks its mix**.
- **Escalating hints when stuck** (B4 ladder), with thresholds per person.
- **Real photos over words** on screens. **Icons + voice** on the quest phone.
- **Routine scaffolding:** morning/bedtime/after-school routines with the same cues every time.
- **Physical visual timers** for transitions.
- **Reminders where they apply:** open the fridge → what expires first is highlighted.
- ★ "Where is the cat food?" → spoken answer + the hutch jewel breathes + the cabinet chirps.

## E. AI layer 🧠

- **Household assistant:** a language model whose tools are the hub's own actions (find, light,
  speak, add to list, create quest). For example: *"Have the kids find the band-aids."*
- **Photo inventory capture:** a photo of an open drawer → item list → confirm → saved.
- **Quest drafting** from real rooms/containers. **Recipe import** from a link or photo.
  **Receipt photo** → prices.
- **Meal-plan suggestions** from stock, budget and preferences.
- **Voices:** local text-to-speech, a character voice per quest phone. Voice input from phones
  first, mic nodes later.
- *Decide later:* cloud model (e.g. the Claude API with tool use) vs. local, and what data may
  leave the house.

## F. Core subsystems (round 1, condensed)

### F1. Floor plan and inventory (deep dive)

**F1.1 Drawing the house**
- ★ **Basic geometry on a snapping grid** (feet and inches). It only needs to be accurate enough to
  recognize.
- **Rooms:** a rectangle tool (click and drag) and a polygon tool for L-shapes. Edges snap to
  neighboring rooms so walls line up. Each room gets a name, color and icon.
- **Levels as tabs:** ★ basement, main floor, upstairs, plus the **garage** and **shed/yard** as
  their own areas. Stairs link the levels.
- **Doors/openings:** simple gaps in walls, used for routes, doorway beacons and the "this way"
  sweep.
- **Trace mode:** put a photo of a real floor plan (a listing plan or a sketch) under the grid. Draw
  a line and say "this is 12 ft" to set the scale, then trace over it.
- **Placing containers:** footprint rectangles that rotate in 90° steps, with an arrow on the front
  edge. They can be floor-standing (hutch), wall-mounted (shelves, hooks) or stacked (upper and lower
  cabinets share a footprint).

**F1.2 Wall views** (found while thinking about the kitchen)
- Upper and lower kitchen cabinets sit on the same spot on the plan, so a top-down plan can't show
  them. **Tap a wall to see its elevation**: lower cabinets, counter and upper cabinets as one long
  split layout.
- So the kitchen pilot is really **two or three wall views** plus the pantry and the hutch.
  ```
  Kitchen, north wall (elevation)
  ┌────┬────┬────┐        ┌────┬────┐
  │ U1◆│ U2◆│ U3◆│        │ U4◆│ U5◆│      upper cabinets
  └────┴────┴────┘        └────┴────┘
  ═════════════════ counter ═══════════
  ┌────┬────┬────┬────────┬────┬────┐
  │Dr1◆│    │    │        │    │Dr2◆│
  ├────┤ L1◆│ L2◆│  sink  │ L3◆├────┤      lower cabinets + drawers
  │Dr3◆│    │    │        │    │Dr4◆│
  └────┴────┴────┴────────┴────┴────┘     ◆ = jewel
  ```

**F1.3 Container editor (the split layout, in detail)**
- ★ Container views with compartments. **Split** a cell into N rows or columns, **drag dividers** to
  adjust, **merge** cells back.
- **Cell types:** drawer, door, shelf, bin, cubby, hook, open space.
- **Interiors:** a door opens onto its own split layout (shelves). A drawer opens onto a **top-down**
  layout (utensil tray, junk-drawer sections).
- **Top-view containers:** chest freezer baskets, toy boxes and drawer organizers are seen from
  above, so every container has a view: front or top.
- **Photo overlay:** take a photo of the real furniture and line the grid up over it. The container
  view then *looks like the real cabinet*, with the compartment highlighted on the photo. This helps
  kids a lot. Each compartment can have an inside photo too.
- **Templates:** hutch, dresser (N drawers), bookshelf, kitchen cabinet run, fridge (French door /
  top freezer / side-by-side), chest freezer, closet, pegboard, toolbox.
  ```
  ┌───────────┬───────────┐   Hutch (pet pantry): rows [1, 2.5]
  │ Drawer L ◆│ Drawer R ◆│     row 1 → Drawer L | Drawer R
  ├───────────┼───────────┤     row 2 → Door L | Door R (2 shelves inside)
  │  Door L  ◆│  Door R  ◆│
  └───────────┴───────────┘
  ```
- **Movable containers:** a bin or tote has its own contents. Moving the bin moves everything in it
  (one move, not twenty).
- The editor shows each compartment's jewel ◆ and sensor, so mapping lives in the same place.
- ★ **The car counts too:** a container (glovebox, trunk, door pockets) → "where's the ice
  scraper?" It's a **movable container whose location changes**: in the garage or out in the
  driveway.

**F1.4 What counts as an item**
- **You choose the detail level for each spot:** a single item (the drill), a group ("Christmas
  lights, 3 boxes"), or a **loose list** ("baking stuff: flour, sugar, sprinkles"). Each line of a
  list is searchable without filling in a form.
- **Quantity modes:** single · count · level (have/low/out) · none ("it's here").
- **Aliases and kid words** ("the cat crunchies"). Search **learns from misses**: "where's the
  crunchies?" → "did you mean cat food?" → yes saves the alias.
- **Photos** so kids can recognize things. **Owner**, so "where are *my* cleats?" works per person.
- **Optional extras later:** value, receipt, warranty end, manual PDF (an insurance inventory;
  "when does the dishwasher warranty end?" ties to the budget purchase); "lent to the neighbor".
- **Seasonal homes:** winter coats in the closet in winter, in attic bins in summer → seasonal swap
  quests.

**F1.5 Getting the first inventory in (the hardest part)**
- **Inventory by demand:** start with the kitchen pilot plus what people actually ask about (the
  friction diary). Every failed "where is…?" offers to save the answer, so the inventory grows from
  real questions, not a weekend of cataloguing.
- **Room sweep mode (phone):** pick a compartment → take a photo → **say or type the list** ("flour,
  sugar, baking soda") → saved → on to the next compartment.
- 🧠 Later: a photo of an open drawer → a suggested list to confirm.
- **Kids help:** an "Inventory explorer" quest. A kid photographs a drawer and says what's in it, an
  adult reviews, and they earn points per compartment. Setup becomes a game.
- **QR labels** printed as you go. Scanning one later opens that compartment.

**F1.6 Keeping it true (self-healing)**
- **Everyday actions feed it:** put-away, cooking, chore consumption, "It's not here", moves ("I
  moved the tape to the junk drawer" via Ask, or drag it on screen).
- **Last verified** date per compartment. Old ones go amber on the console, and **spot-check
  quests** show the photo and ask "still right?" (yes / fix it).
- **Home place vs. current place** → tidy-up quests that light where things belong.
- **Door sensor history:** a cabinet nobody has opened in a year → a decluttering hint.

**F1.7 Views**
- **House:** levels and rooms, with overlays (active quests, nodes online, stale areas,
  most-searched spots).
- **Room:** plan + containers; tap a wall for its elevation.
- **Container:** front (with photo overlay) → compartment → contents.
- **Kid view:** picture-first path cards: room photo → cabinet photo with the glowing spot → item
  photo.
- **Power-user list:** every item in a filterable table (for the console).
- **Answer view:** breadcrumb + a mini map, starting from the room the asker is in when that's known
  (the kitchen screen knows where it is).

**F1.8 Data notes**
- Place kinds: level, room, wall, container, compartment, **spot** (J1), movable container,
  vehicle. Each container has a view (front / top).
- Geometry: room polygons; container footprint + rotation + front edge; a split tree for fronts and
  interiors; an optional photo with the grid aligned to it.
- Item: name, aliases, photo, quantity mode, owner, home place, current place, last verified, tags,
  optional value/warranty.
- Found in the walkthroughs: per-use consumption estimates (J1), use place vs. overstock (J2),
  learned home places (J2), last seen (J3).
- ★ The fridge is a container whose food is shared with recipes and the budget.
- Compartment → node + jewel (+ optional switch/touch input).

### F2. Kitchen and recipes (deep dive)

**F2.1 Recipe book**
- A recipe card: title, photo, ★ instructions, ★ base yield, active vs. total time, tags (quick,
  freezer-friendly, kid-helps, slow cooker).
- **Equipment** too: the slow cooker is an *item* with a place, so "where's the slow cooker?" lights
  its shelf.
- **Ingredients:** qty + unit + food + prep note ("diced"); groups (sauce / dough); optional
  ingredients and **substitutes** ("or chicken thighs").
- **Steps:** each step names the ingredients it uses **with the scaled amount inline** ("Add 2 cups
  stock"), plus timers, oven temperature, equipment and a **kid-can-help** flag.
- **Advance prep:** "thaw the chicken" or "marinate overnight" becomes a reminder or quest **the day
  before**, and the freezer jewel lights.
- ★ **Yield scaling:**
  - scale by servings, or to **what we have** ("I have 1.5 lb of chicken" → the whole recipe scales
    to it);
  - sensible rounding (whole eggs, ¼-cup steps) and tidy units (16 tbsp → 1 cup);
  - pan-size conversion later (8×8 → 9×13).
- **Cook log:** date made, servings, who cooked, notes ("less salt next time"), **ratings per
  person** (kids' 👍/👎). Shows "last made 3 weeks ago" and "everyone likes it".
- **Getting recipes in** (your recipes are a mix of everything):
  - ★ **typing them in is the main way**, with an **optional source link** and **photos** on any
    recipe (the card, the cookbook page, the finished dish);
  - helpers later: pasting a web link pre-fills the form (most recipe sites embed structured recipe
    data, so no AI is needed), and 🧠 a photo of a card can pre-fill it too.
- **Family versions:** variants of one recipe ("Grandma's way").

**F2.2 Foods, products, stores, prices**
- ★ **Food** (generic, what recipes ask for) ↔ **Product** (brand, package size, barcode, store,
  price).
- **The stores you actually use** (the budget data shows Big Y, Walmart, BJ's), each with an **aisle
  order** for the list.
- **Price history** from receipts or typed in the store → **unit price** across stores ("cheapest per
  oz at BJ's").
- ★ **Two costs per meal:** *ingredients used* ($8.40 of what's in the pantry) vs. *buying it all
  new* ($14 in whole packages).
- **Staples** (salt, oil, spices) are flagged so they don't clutter costs, and tracked as levels
  only.

**F2.3 Meal plan ★ (dinners only)**

| Slot type | Example | Ties into |
|---|---|---|
| Recipe (+ servings) | Chili for 4 | shopping list, cooking mode |
| **Cook double → leftovers** | Chili Monday, leftovers Wednesday | the leftovers container in the fridge |
| ★ **Eat out** | Thai place, about $60 | budget, as a planned expense |
| Takeout / fend for yourself / skip | | budget / nothing |

- ★ **Plan fresh each week** (decided): a short weekly planning session on the kitchen screen or a
  phone, filled in from suggestions:
  - recipes everyone rated well that you haven't had lately;
  - what's in stock or about to expire;
  - the week's grocery target;
  - quick options for busy nights.
- Shortcuts for fast weeks: "repeat a past week", "last week's favorites". Rotation templates (fixed
  lists, theme nights) stay as an optional later idea.
- **Servings set themselves** from who's home (phones/presence), later from a calendar.
- **Busy nights** → quick or slow-cooker meals (a calendar link later).
- **Use it up:** suggestions that use what's in stock or about to expire, for a cheaper week.
- ★ **Weekly grocery target** from the budget: the plan shows the estimated week vs. the target.
- **Kids take part:** "Chef's choice" (each kid picks one dinner a week from an approved list,
  which also works as a reward), or a family **vote** on the kitchen screen or phones.

**F2.4 Shopping list**
- **Generated:** the plan's needs (scaled) − stock − what's already on the list + staples below par
  + manual adds.
- **Add from anywhere:** Ask ("add milk"), Siri ("add milk to Hearth"), the kitchen screen, low stock
  from chores, "It's not here".
- **Smart merging:** two recipes need 1 + 2 onions = 3 → buy the 3 lb bag (rounds up to whole
  packages).
- **Split by store** (best price, or where we usually buy it).
- **In-store mode (phone):**
  - grouped by aisle, check things off;
  - **type the price as you go** (optional; fits how you already log by hand);
  - running total vs. the target;
  - "they're out" → mark a substitute, and the plan updates.
- **Live and shared:** your wife is at the store, you add something at home → it shows up on the
  list in the store with a ping.

**F2.5 Cooking mode (kitchen screen + voice + jewels)**
- **Gather mode** (the big fusion moment): every compartment holding an ingredient or tool for the
  recipe **lights at once** in the cook's color, even the slow cooker in the garage. Each light goes
  off as you take the item (door switch or a tap).
- **Steps** big on the touch screen and read aloud, with scaled amounts inline.
- **Hands-free "next":** for messy hands, a **wave sensor** (IR or ultrasonic proximity, from your
  sensors) or a knee/foot button. Voice "next" later 🛒 (needs a mic).
- **Named timers** on the LED bar + spoken: *"The pasta is done."*
- **Co-op cooking:** kid-helps steps go to a kid's quest phone at the same time: *"Kid B: wash the
  lettuce."*
- **When it's cooked:** ingredients come out of stock, a **leftovers item** is created with today's
  date, and the next day everyone gets a rating prompt ("How was the chili?").

**F2.6 Fridge and freezer**
- ★ The fridge is a container (split layout) whose food is shared with recipes and the budget.
- **Freezer map** (shelves/bins) with frozen-on dates. This is where food gets forgotten, so a "use
  soon" list feeds the plan.
- **Leftovers:** each container has a made-on date → the fridge jewel goes amber on day 3 → "eat the
  leftovers tonight?" Labels: numbered or color-dot lids mapped in the system (a thermal printer for
  date labels later 🛒).
- **Temperature probes** (if your sensors include something like DS18B20s) + a door-open alarm.

**F2.7 Put-away and arrival** (from J2)
- The put-away station (item-first, cold items first), the arrival trigger, trip ↔ bank-charge
  matching, one tap to "stock everything".
- **The same station works for dishes:** kids unloading the dishwasher tap "plate" → the right
  cabinet jewel lights.

**F2.8 Budget link ★** (through the bridge)
- The plan → **projected** weekly groceries and eat-out events on the budget timeline.
- Budget actuals (transactions tagged *groceries*, *eating out*, *pets*) → **plan vs. actual** per
  week, cost per meal over time, eating out vs. the home-cooked equivalent.
- **Pet costs from consumption:** scoops per day × price per bag → a monthly cat food cost.

**F2.9 Kitchen quests (the flywheel)**
- Thaw the night before · set the table · help cook · put away groceries · unload the dishwasher ·
  pack lunches (a checklist quest, outside the dinner planner) · eat the leftovers · refill a staple.

### F3. Quest board
- ★ Guides one step at a time; ★ steps link to containers/items (→ jewels); ★ rewards.
- Check types: Done on the phone, node button, touch pad, door opened, phone nearby, photo, parent
  confirm.
- **Quest instance states:** offered → accepted → step 1…n → done | expired | reassigned | done by
  an adult (snoozed is a pause).
- **Step anatomy:**
  - target (place / item / chore spot);
  - short text + icon + a spoken line (+ an optional photo);
  - completion trigger(s);
  - hint chain;
  - flags: *return step* (auto-added when a step takes something out), *any order*.
- **Turn rotation:** a quest can rotate between kids on a schedule, and the kitchen screen shows
  whose turn it is.
- **Co-op quests** (J2): a shared pool of tasks, several person colors live at once, points per
  item + a team bonus (LED timer bar).
- **Escalation ladder:** every rung can be toggled and its delay set. ★
- The flywheel: recipe → "help cook"; shopping → "put away"; low stock → "refill"; out of place →
  "tidy up".
- Surfaces: **quest phone** (kids), kid shell on a screen, adult shell, master console.

### F4. Budget bridge (later)
- Hub → budget: planned groceries, eating out, rewards. Budget → hub: actual transactions.

### F5. Rewards and progression (deep dive)

**Already decided:**
- ★ points count right away;
- ★ claiming a reward needs a parent's OK;
- ★ reward types: personal items, toys, trips, outings;
- rewards attached to quests or bought in a shop;
- gentle gamification that can be switched off.

**F5.1 Three kinds of progress (kept separate on purpose)**

| | What it is | Spent? | Shows on |
|---|---|---|---|
| **Stars** | Currency for the reward shop | Yes | The phone; the progress bar toward a goal |
| **XP → levels** | A lifetime total that only grows | Never, so buying a reward never costs a level | Level-up celebrations, unlocks |
| **Badges** | Milestones (Pet Hero, 7-day streak, first co-op, Inventory explorer ×50) | No | A badge wall on the kid view and the kitchen screen |

- **The family jar** (★-inspired): a shared pool for **family rewards** such as the trip. Everyone's
  quests add to it, adults' included. *"Aquarium trip: 340 / 500 family stars"* shows on the kitchen
  screen and the health bar. This covers "a trip for completing a set of tasks" in a way that makes
  siblings teammates.

**F5.2 Earning**
- **Base stars** by effort (small / medium / big), set per quest.
- **Bonuses:** on time, streaks (a gentle multiplier), co-op team bonus, finishing without Help, the
  first time a quest is done, **helping a sibling**.
- ★ **Game Master bonus** from your console, with a logged reason.
- **A surprise "lucky star"** now and then, kept rare.
- **Stars are never taken away.** A missed quest simply expires. An optional "streak shield" saves a
  streak on a sick day.

**F5.3 The reward catalog**
- Each reward has:
  - a name and picture;
  - a star cost, *or* "attached only";
  - which kids can claim it, and limits (once a week);
  - a **real money cost** (→ a planned expense in the budget);
  - a lead time ("a trip needs scheduling").
- **Kinds:** ★ personal items, toys, trips, outings; experiences (stay up late, movie-night pick,
  **Chef's choice** dinner); privileges (screen time).
- **A goal reward per kid:** they pick what they're saving for, and the phone shows the bar filling
  ★. Saving up teaches waiting.
- ★ **Attached rewards:** a quest or questline grants a specific reward (Pet Hero → choose a cat
  toy).
- **Mystery rewards:** the reward chest's contents stay hidden until it opens.

**F5.4 Claiming** (with the decided parent OK)
```
kid taps Claim → stars on hold (not spent yet) → your console/phone: Approve · Not today (+ reason) · Schedule (trips)
   approved  → stars spent, reward "to deliver" → delivered → kid confirms "got it!" (fanfare)
   not today → stars return
```
- Rewards with a money cost show up as planned spending for the budget. A monthly reward cap can
  come from the budget too.

**F5.5 Levels and unlocks**
- **A theme per kid** (knight, space explorer, pet ranger…), picked by the kid, with level titles to
  match. Tailored per kid later, as decided.
- **Level-up celebration:** a fanfare on the phone, **the whole house sweeps in their color**, and
  the kitchen speaker announces it. Each part can be toggled.
- **Cosmetic unlocks:** new ringtones, buddy voice lines, phone avatars and animations, color shades.
- **Privilege unlocks:** bigger quests with bigger rewards. At a high level, **kids can give
  quests**, to siblings or to parents ("Dad: build a pillow fort").
- **Life-skills tracks:** XP per area (Kitchen, Pets, Tidy, Outdoor, Garage). Levels unlock harder
  real-world tasks (using the stove with an adult, mowing), so the quest board becomes a
  **life-skills curriculum** that grows with each kid.
- **Story questlines and seasonal events:** the buddy voice tells the next chapter of a story with
  each quest done. Limited-time events ("Spring cleaning saga", "Holiday helper") have their own
  badges.

**F5.6 Fairness between kids**
- **Co-op over competition:** no sibling leaderboards by default. Shared screens show the family
  jar, not rankings. Friendly competitions only as opt-in events.
- Kids of different ages may need different star values for the same quest (open question).
- ★ **Adults earn too** (decided): a date night, a new tool. It models the behavior, and adults'
  quests fill the family jar.

**F5.7 Real-world tie-ins** ⚙
- The reward chest (B8), the family jar on the health bar (B6), the house-wide level-up sweep.
- **A token dispenser** 🛒 (servo): drops a real coin or chip when a quest finishes, so the youngest
  get something to hold. A fun maker project.
- Printed vouchers later (thermal printer 🛒).

**F5.8 Money link** (optional, parents decide)
- ★ **Decided: stars stay separate from money.** The allowance / kids' savings-jar idea is parked.

**F5.9 Console controls and data**
- **Game Master:**
  - grant or adjust stars, always with a reason;
  - create rewards and approve claims;
  - set the stars ↔ money rate;
  - switch gamification on or off per kid;
  - schedule events;
  - watch the **economy** (stars earned vs. spent per week, so rewards don't inflate).
- **Data:**
  - an append-only **star ledger** (earn, hold, spend, return, adjust);
  - an XP ledger and badge awards;
  - the reward catalog, claims (with states), goals and level settings.

## G. Cross-cutting

- ★ **Central search** + Ask bar (typed/spoken). Answers = sentence + path + *Show me* (fires
  jewels/voice).
- **Ask from any phone** (J3): Android → the Ask bar mic. iPhone → a **"Hey Siri, Ask Hearth"**
  Shortcut that sends the question to the hub and speaks the reply (the same tool already used for
  the Wallet automation).
- **Answer behaviors:** *Show me* lights the jewel in **the asker's color**; follow-up questions
  when it's ambiguous; **Show all** lights every match; unknown → "where is it?" and saved.
- ★ **Text-to-speech** for quests, Ask answers and quest phones.
- One **event bus**: physical and digital events in the same stream, which automations listen to.
- Photos on anything, history with undo, nightly backup.

## H. Architecture sketch (tentative)

- Go modular monolith on the home PC: `core`, `inventory`, `kitchen`, `quests`, `ask`, `devices`,
  `signals` (signal language + priority), `voice` (text-to-speech + clip cache), `automations`,
  later `bridge`.
- One Vue PWA, three shells: **master console**, **adult**, **kid**. Quest phones get a compact
  device API.
- Device bus: MQTT with a broker inside the hub; clips/config over HTTP.
- SQLite + photos/ + audio clip cache.

## J. Walkthroughs

### J1. "Feed the cat", start to finish

**Set up once (console):**
- daily at 5:30 pm, rotating between Kid A and Kid B;
- three steps, worth +5 ⭐;
- counts toward the **Pet Hero** questline: 7 in a row → pick a cat toy at the pet store;
- the cat food is in Hutch › Bottom-left door, which has a door switch;
- the bowl is a **chore spot** by the back door with a big button.

| # | Moment | Quest phone (kid) | House | Your console | Data |
|---|---|---|---|---|---|
| 1 | 5:30, the schedule fires | Docked: rings with Kid A's motif. Screen: "🐱 Feed the cat +5⭐". Buddy voice: *"Quest time! The cat is hungry."* | Hutch door jewel: dim glow in Kid A's color. Kitchen screen: "Today: Kid A feeds the cat". | Card appears under *Active*, timer starts | offered |
| 2 | Kid undocks, presses OK | *"Step 1 of 3: get the cat food. Kitchen, hutch, bottom-left door."* (shown + spoken) | | accepted | accepted |
| 3 | Kid walks into the kitchen | "Warmer" beeps speed up | The node senses the phone → the jewel **breathes** in Kid A's color, one chirp | "Kid A near the hutch" | presence: kitchen |
| 4 | Kid opens the door | "Got it ✓" | Door switch → jewel green sparkle | Step 1 ✓ 5:31 | door opened by Kid A |
| 5 | Step 2 shows | "Fill the bowl: 1 scoop" + scoop icon | The bowl button glows in Kid A's color | | |
| 6 | Kid presses the bowl button | "✓ Now put the food back" | The hutch jewel breathes again (the return step) | Step 2 ✓ | cat food −1 scoop → about 9 days left |
| 7 | Kid closes the hutch door | Fanfare. "+5⭐ · Pet Hero 4/7" | Jewel green burst, then off. The family health bar ticks up. | Quest ✓. Trail: 5:31 open · 5:32 bowl · 5:33 close | points, streak |
| 8 | Kid docks the phone | *"Great job! See you tomorrow."* | | | phone home |

**When things go wrong**

| Situation | What happens |
|---|---|
| No response | 5:40 ring again → 5:50 the kitchen voice node: *"Kid A, the cat is still hungry!"* → 6:00 your console/phone. **Every rung can be switched on or off** and its delay changed. |
| Can't find it (Help) | Console pings: "Kid A needs help: get the cat food". You tap **Show them** (flash + beep + *"Bottom-left door!"*) or **Say…** (your typed text spoken on their phone). |
| The food isn't there | Phone reply **"It's not here"** → item flagged missing/out → you're notified, it's added to the shopping list, a "refill cat food" quest goes to an adult. |
| Door left open | After 2 min: the jewel goes amber + chirps, the phone says *"Close the hutch door!"* |
| Kid busy or away | Snooze (limited, e.g. once for 10 min); you drag the quest to the other kid; or **"Done by me"** closes it and tells the kid. |
| Battery low / hub down | The phone keeps the current step and queues presses. The kitchen screen and voice node take over. |
| Steps done in another order | Steps can be marked *any order* (e.g. "fresh water" alongside "fill the bowl"). |

**Gaps this walkthrough found** (now sorted into F1/F3 and the open questions)

1. **Turn rotation** + "whose turn" on the kitchen screen (stops arguments).
2. **Presence:** who's home (phone docked or on Wi-Fi) before a quest is offered.
3. **An automatic "put it back" step** whenever a step takes something out.
4. **Chores as consumption sensors:** each feeding = −1 scoop → a stock estimate → automatic
   shopping list and refill quest.
5. **"It's not here"** → the inventory corrects itself.
6. **Door-left-open reminders** (useful well beyond quests).
7. **Snooze/decline rules, reassign, "Done by me."**
8. **The event trail as gentle verification** (trust by default) instead of photo proof.
9. **Chore spots** as a kind of place: points on the floor plan, not only containers.
10. **Ordered vs. any-order steps.**
11. **Lines for every moment** (offered, step done, help, complete) with some variety, plus
    **parents' own recorded voice lines** ("Good job, buddy!"), the most personal touch available.
12. **A quest window** (5:30–7:00) with an on-time bonus, never a penalty.
13. **Themed rewards:** Pet Hero → choosing a cat toy, which becomes a planned expense for the
    budget.

### J2. "Put away groceries" (a co-op quest after shopping)

**Trigger:** an adult taps **I'm home** on the shopping list. The hub builds the quest from the
items checked off in the store, and each item already knows its home place.

**The put-away station:** the kitchen touch screen + the kitchen voice node (+ a barcode scanner
🛒). It starts from the item, not the list: **pick up anything, and the house tells you where it
goes.**

| # | Moment | People | House | Your console | Data |
|---|---|---|---|---|---|
| 1 | Adult taps I'm home | Kids' phones ring: *"Co-op quest: put away groceries! 24 items"* | Kitchen screen → put-away mode: a picture grid of the trip's items, **cold items first** | Co-op card: 24 items, who has joined | trip: home |
| 2 | Kids arrive | Phones: "You're in! Grab anything from a bag" | The screen knows who's there from phone proximity (or an avatar tap) | Kid A and Kid B joined | |
| 3 | Kid A holds the milk and taps its picture (or scans it) | Phone speaks: *"Fridge, door shelf"* | Fridge-handle jewel breathes in Kid A's color | | |
| 4 | Kid B taps the pasta at the same time | *"Pantry, shelf 2, left"* | Pantry shelf-2 jewel breathes in Kid B's color, so two colors are live at once | | |
| 5 | Each item goes away | Done on the phone, the door switch, or just tapping the next item | Green sparkle | 2/24 · A: 1 · B: 1 | milk → have, pasta +2 |
| 6 | A product nobody has placed yet | Screen: *"Where does this go?"* → an adult taps a compartment on the cabinet picture | That jewel blinks to confirm | | **home place learned**. Automatic next trip. |
| 7 | The shelf is full | "It's full" on the phone → pick another place on the screen | | | overstock place recorded |
| 8 | Last item, then "put the bags away" | Fanfare. Points per item + a team bonus if under 10 min (LED timer bar). | Health bar ticks. The bag-hook jewel breathes for the last step. | Quest ✓, trip closed | List closed. This week's meals: "all ingredients in ✓". |

**Branches**

| Situation | What happens |
|---|---|
| An adult in a hurry | **One tap: "Stock everything at its home."** No quest, no lights, the inventory still updates. Adults never get extra friction. |
| An item not on the list (impulse buy) | "Not on the list" → pick from the catalog or add a new product → place it. |
| A kid quits halfway | Points for the items they did. The rest go back to the pool or to an adult. |
| Receipt | Photo now or later 🧠 → item prices. The trip is matched to that bank charge for the budget bridge. |

**Gaps found**
1. An **item-first put-away station** instead of a list.
2. **Who's at the shared screen:** phone proximity or an avatar tap.
3. **Learned home places:** asked once, remembered.
4. **Use place vs. overstock place.**
5. **Cold items first.**
6. **Co-op quests:** a shared pool, several colors live at once, points per item, a team bonus.
7. **One-tap "stock everything"** for adults.
8. **Unlisted items.**
9. **Trip ↔ bank transaction matching.**
10. **An arrival trigger.**

### J3. An adult asks "Where is the cat food?"

| Moment | What happens |
|---|---|
| You ask on your Android phone | The Ask bar mic (browser speech): *"where's the cat food"* |
| Your wife asks on the iPhone | **"Hey Siri, Ask Hearth"**: an iOS Shortcut sends the dictated question to the hub and speaks the answer back, the same Shortcuts tool already used for the Wallet automation. |
| The hub works it out | "cat food" matches an alias → two places: the open bag and the spares |
| The answer (spoken + shown) | *"Cat food is in the hutch, bottom-left door. One more bag is on the garage top shelf."* |
| Show me | The hutch jewel flashes in **the asker's color** for 30 s. Asked from the kitchen screen, the kitchen speaker answers. |
| Ambiguous ("where's the tape?") | *"Scotch, duct or painter's tape?"*, or **Show all**: every match lights at once. |
| Unknown | *"I don't know where that is yet. Where is it?"* → pick the place, saved. |
| Things that move (keys, remote) | **Last seen:** *"Last put in the hutch drawer on Tuesday."* |

**Gaps found:** the iPhone "Ask Hearth" Shortcut; follow-up questions when ambiguous; Show all;
unknown → save it; last seen.

## I. Open questions (growing list)

1. The kids' ages and reading levels (icons vs. words on the phone, voice personality).
2. Which ESP32 variants (S3 with PSRAM? C3?), screen controllers and touch types.
3. Quest phone power: do you have small LiPos + charger boards, or should the first version be
   tethered/docked only?
4. Jewel mounting: face-mounted, hidden in the gap, or inside edge? (Probably your wife's call.)
5. Firmware: ESPHome first, or custom from day one?
6. Inventory scope: food + "things people ask about", or more?
7. Cloud vs. local AI, and what data may leave the house.
8. Points economy: shop, fixed rewards, or both?
9. Build order once we stop brainstorming.
10. Project name.
11. Turn rotation: fixed schedule, or fairness-balanced? Can kids swap turns?
12. Can kids snooze or decline a quest, and how often?
13. Where do the escalation toggles live: household, kid or quest level, or all three with the most
    specific winning?
14. Co-op points: by items done, equal shares, or a team bonus?
15. A barcode scanner for the put-away station: worth buying, or tap pictures on the screen?
16. The stores you use regularly: Big Y, Walmart, BJ's, others?
17. Prices: type them in the store, or from receipts later?
18. Any dietary needs or allergies to plan around?
19. Is there a floor-plan image to trace (a listing plan or a sketch)?
20. The order for inventory after the kitchen: household supplies, kids' things, garage/tools,
    seasonal storage?
21. The insurance/warranty side of inventory: interested, or keep it out?
22. Same quest, same stars for every kid, or scaled by age/effort?
23. ~~Stars ↔ allowance money~~: answered, kept separate.
24. ~~Do adults earn too?~~ Answered: yes, plus the family jar.
25. A theme per kid for levels and their phone (knights, space, pet rangers…), picked by each kid?

## Parking lot (said in passing, not sorted yet)

- *(empty)*

---

## (Superseded)

The boiled-down result is [design.md](design.md).
