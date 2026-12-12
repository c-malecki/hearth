# Working with Claude's agents

Hearth is set up for **three Claude agents at most**: the main one you talk to, and two helpers with
one job each. Everything that defines them is plain text in this repo, so it comes along with
`git pull` on any machine.

## The idea in one minute

When you run `claude` in this folder, you talk to the **main agent**. It can do the work itself, or
hand a separate job to a **subagent**: another Claude with its own instructions and its own tools,
which starts fresh, does the job, and sends back one report. The main agent reads the report and
tells you the result.

Why bother:
- **One clear job each.** The firmware agent only knows the board and the protocol; the checker only
  checks.
- **Limits you can see.** The checker has no way to edit files. Nobody can flash or commit.
- **A clean context.** Long build logs stay in the subagent; you get the summary.

The cost: a subagent knows nothing about your conversation, so the main agent has to brief it, and
each one takes time and usage. Small tasks stay with the main agent.

| Agent | Job | Tools | Can't |
|---|---|---|---|
| **Main** | Talks with you, plans, writes the hub (Go/Vue), briefs the others, reports to you | all | commit, flash |
| **`firmware`** | ESP-IDF C code in `firmware/jewel-node/`, to the [device protocol](device-protocol.md) | read, edit, write, search, shell | flash, commit, start agents |
| **`checker`** | Runs the checks and reviews a finished change | read, search, shell | edit anything, commit, start agents |

## The files

| File | What it is |
|---|---|
| `CLAUDE.md` | The project's rules. Claude reads it at the start of every session: the commands, the standing rules (no commits, never `./data`, LEDs only), your three working principles, and the agent roster. |
| `.claude/agents/firmware.md` | The firmware agent. |
| `.claude/agents/checker.md` | The checker. |
| `.claude/settings.json` | Permissions for everyone working in this repo (below). |
| `.claude/settings.local.json` | Optional, your own overrides on one machine. Git ignores it. |
| `Makefile` → `make firmware` | The only way agents build firmware. |

**An agent file** is a short header, then instructions in plain English:

```markdown
---
name: checker                      # what it's called
description: Verifies a finished…  # tells the main agent when to use it
tools: Read, Grep, Glob, Bash      # the only tools it gets (no Edit or Write here)
---

You verify a change someone else made to Hearth. You never edit files. …
```

Leaving the `Agent` tool out of `tools` means a subagent can't start agents of its own. That keeps
the count at three.

**`settings.json`** has two lists:
- `allow`: commands that run without asking you each time (`make check`, `make e2e`,
  `make firmware`).
- `deny`: things that never run:
  - the built-in agent types (`Agent(Explore)`, `Agent(Plan)` and the others), so only these two
    helpers exist;
  - `git commit` and `git push` (you handle git);
  - `idf.py` and `esptool.py`. Agents build through `make firmware`; flashing and the serial
    monitor stay with you.

The one built-in left on is `web-fetch`. It's how Claude reads a web page (the ESP-IDF docs, for
example), not a worker. To turn it off too, add `"Agent(web-fetch)"` to `deny`.

## Setting up a new machine

The agent setup comes with the repo. What each machine needs:

1. **Claude Code**: install it, then sign in (`claude`).
2. **The repo**: `git clone` it (or `git pull`), then run `make check` once to confirm Go and Node
   work.
3. **ESP-IDF v5.5** (Debian; the packages are from Espressif's Linux guide):

   ```sh
   sudo apt-get install git wget flex bison gperf python3 python3-pip python3-venv \
     cmake ninja-build ccache libffi-dev libssl-dev dfu-util libusb-1.0-0
   mkdir -p ~/esp && cd ~/esp
   git clone -b release/v5.5 --recursive https://github.com/espressif/esp-idf.git
   cd esp-idf && ./install.sh esp32c6
   echo "alias get_idf='. ~/esp/esp-idf/export.sh'" >> ~/.bashrc
   ```

   `release/v5.5` follows the latest 5.5 bugfix release. If you install somewhere other than
   `~/esp/esp-idf`, set `IDF_PATH` before running `make firmware`.

   Why 5.5 and not 6.x: 5.5 supports the C6 fully, the LED, MQTT and storage components are mature
   on it, and most examples are written for 5.x. 6.0 removed old drivers and changed other things;
   moving up later is a deliberate step.
4. **Serial port access**: `sudo usermod -aG dialout $USER`, then log out and back in.
5. **Check:** in the repo, run `claude`, then type `/agents`. It should list `firmware` and
   `checker`. `make firmware` should build (once the firmware exists) or say clearly what's missing.
6. **Optional: Claude's memory.** Claude keeps notes about you and your projects outside the repo, in
   `~/.claude/projects/<the folder's path>/memory/`. The repo's `CLAUDE.md` carries the important
   rules anyway. To bring the notes along, copy that folder to the same place on the new machine.

## Day to day

1. **Ask the main agent normally**, for example "write the jewel node's pairing" or "make Show me
   last a minute". You can also name a helper: "have the checker review this".
2. **The main agent decides** whether to do it itself or brief `firmware`.
3. **`checker` verifies** before you're told it works.
4. **You get the result:** what changed, what passed, and for firmware, what to do on the board.
5. **You flash:**

   ```sh
   get_idf
   cd firmware/jewel-node
   idf.py menuconfig                           # first time: Wi-Fi, the hub's address
   idf.py -p /dev/ttyACM0 flash monitor        # Ctrl+] leaves the monitor
   ```

   If something's off, paste the monitor log back to the main agent.
6. **You commit** when you're happy. Agents never do.

## Changing it

- **Edit a role:** change the instructions in its `.claude/agents/*.md` file. It applies the next
  time that agent starts.
- **Add a project rule:** put it in `CLAUDE.md`, the one place for rules.
- **Allow or block a command:** edit `.claude/settings.json`, or use
  `.claude/settings.local.json` for this machine only.
- **Use more agents:** add a file to `.claude/agents/`. The three-agent limit is just this setup's
  choice; nothing else enforces it.
- `/agents` in Claude Code lists them and can create or edit them interactively.
