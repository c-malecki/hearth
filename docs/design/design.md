# Hearth design draft (v0.2, 2026-12-09)

> Boiled down from the giant brainstorm, which is kept as is in the [brainstorm](brainstorm.md).
> Bracketed refs like [B3] point to its detail. **v0.2:** the budget is out of scope, and the build
> order is now "cuts" that start with inventory. "Hearth" is still a placeholder name.

## 1. What Hearth is

A personal system for our household that **automates and augments everyday life** with software,
hardware and AI. It knows **where things are, what's for dinner and what needs doing**. It uses the
house itself (lights, sounds, voices) to guide each person through it. It's built for our family
first. The parts that generalize may later become a consultancy offering.

## 2. Principles

1. **Fuse the real and the digital.** The house points, speaks and notices.
2. **Guidance over polish.** Any message can be light, sound, voice, picture or text, mixed per
   person.
3. **Remove friction.** No data entry that doesn't pay back. Adults always have a one-tap path.
4. **One connected household.** Places, items, food, quests and rewards all link to each other and
   are all searchable.
5. **Local and ours.** A home PC hub, no cloud required. The generic engine stays separate from our
   household's configuration.
6. **Toggles everywhere.** From the master console, you can switch any behavior on or off, per
   person.

## 3. Decisions

| Area | Decision |
|---|---|
| Stack | New project · Go + SQLite · Vue 3/TS/Naive UI PWA · an always-on home PC as the hub · ESP32 satellites |
| People | Adult and kid profiles with different interfaces. **You get a separate master console.** |
| Physical | Kitchen-area pilot (hutch/pet pantry, pantry, kitchen cabinets). **Jewel-per-door/drawer** markers. Kids carry a **minimal quest phone** (toy-phone shell) with a dock. |
| Quests | Every escalation rung can be toggled. Points count right away. **Claiming a reward needs a parent's OK.** |
| Rewards | **Adults earn too**, and everyone fills a **family jar**. **Stars stay separate from money.** |
| Kitchen | Dinners only · plan fresh each week with suggestions · recipes typed in with optional links and photos |
| House | Basement, main floor, upstairs, garage, shed/yard, the car. Inventory: kitchen first, then supplies, kids' things, garage/tools, seasonal storage. |
| Parts on hand | ESP32/STM32, SPI screens (one touch), monochrome OLEDs, addressable LEDs, microSD, sensors, piezo buzzers, **salvaged toy speakers + I2S amps**, a few switches, toy shells, project boxes |
| Budget | **Out of scope for now.** No budget links anywhere. |
| Build approach | **Every interface prototyped in the browser, with the hardware mocked.** Each cut is a working app. **Inventory first, standalone.** |

## 4. One evening with Hearth (the whole idea in six moments)

1. **5:30** Kid A's quest phone rings: *Feed the cat*. The hutch door's jewel glows in Kid A's color
   and **breathes** as they walk up. Opening the door completes the step. Then the bowl button, then
   putting the food back. A fanfare plays: +5 ⭐ and the family jar ticks up. The cat food stock
   estimate drops by one scoop. [J1]
2. **5:40** Your wife asks *"Hey Siri, ask Hearth where the band-aids are."* The answer is spoken,
   and the right drawer flashes in the asker's color. [J3]
3. **5:45** Kid B is stuck on a step and long-presses **Help**. Your console pings, you tap **Show
   them**, and the cabinet flashes, beeps and says *"Over here, bottom drawer!"* [B4, C]
4. **6:00** Chili night. **Gather mode** lights every compartment holding an ingredient or tool.
   Steps are read aloud, and you wave to go to the next one. Kid B's phone says *"Wash the
   lettuce."* An LED bar counts down the timer. [F2.5]
5. **7:00** After dinner the leftovers are logged with today's date. Tomorrow everyone gets a 👍/👎
   prompt for the chili. [F2.5–6]
6. **Saturday** You're home from the store. The kids join a co-op **put-away** quest: pick up
   anything, tap it, and its home lights in your color. [J2]

## 5. The pieces

| Piece | What it covers |
|---|---|
| **Places & inventory** [F1] | Floor plan by level (basic geometry, trace mode); **wall views** for cabinet runs; **split-layout containers** with photo overlay and interiors; items as single/count/level/loose list; aliases + learning from misses; use place vs. overstock; last verified + spot-check quests; the car as a movable container |
| **Ask** [G, J3] | One search across everything, typed or spoken. Answer = a sentence + path + **Show me** (jewel in the asker's color). Follow-up questions; Show all; unknown → save it. |
| **Quests** [F3, J1] | Ordered steps, each with a target (place/item/chore spot), a spoken line and triggers (phone Done, node button, touch pad, door switch). Turn rotation, return steps, co-op quests, escalation ladder, remote assist. |
| **Rewards** [F5] | Stars (spent), XP and levels (never spent), badges, the family jar; a goal reward per kid; attached and shop rewards; claim → parent OK → delivered |
| **Kitchen** [F2] | Recipes with scaling (servings or "what we have"), weekly dinner plan with suggestions, shared live shopping list, put-away station, gather + cooking mode, leftovers, prices/stores |
| **Devices & signals** [B] | Marker nodes (jewels + buzzer), voice nodes (toy speakers + I2S), quest phones + docks, the kitchen terminal. One **signal language** across all of them. |
| **Master console** [C] | Live house map, direct controls (flash and beep, speak anywhere), Game Master powers, automations, device lab with LED mapping, **simulation mode** |

## 6. Core concepts

- **Person:** a profile (adult/kid), color, signature sound, channel mix, stars/XP.
- **Place:** a tree of level › room › wall/container › compartment, plus spots. Geometry or a split
  layout, an optional photo, a jewel/sensor mapping.
- **Item:** something at a place (single / count / level / list entry), with aliases, owner, home vs.
  current place, last verified.
- **Food ↔ Product:** what recipes need vs. what stores sell (package size, price history).
- **Recipe · Meal slot · Shopping list · Trip.**
- **Quest → Steps** (target, line, triggers, flags) with instance states; **Reward · Claim**; a star
  ledger and an XP ledger; badges; the family jar.
- **Node → Segments** (jewels); **Signal** (pattern + color + priority + timeout); **Event** (one
  stream for physical and digital happenings).

## 7. Architecture

```
Phones/PCs (Vue PWA: console · adult · kid) ──REST──┐
iPhone Siri Shortcut ("Ask Hearth") ────────────────┤      Hub (home PC, one Go binary)
                                                    ├──▶ core · places · items · ask · quests · rewards
ESP32 nodes + quest phones ──MQTT (embedded)────────┤     kitchen · devices · signals · voice (Piper)
                                                    │     automations · event bus · SQLite + photos/
                                                    └── (real ESP32 nodes over MQTT from cut 4)
```

- **"Dumb nodes, smart hub":** nodes only know segments, patterns, tones, clips and input events. The
  hub owns all the meaning. [B9]
- **Simulation first:** virtual nodes and phones in the console render the exact same signals. [B10]

## 8. Signal language (summary) [B3]

Your color = for you · **breathe** = your current step · **flash** = over here · sweep = this way ·
green = done · amber = attention · red = alarm · draining bar = timer. Priority: alarm > find-it >
current step > waiting glow. Quiet hours = light only. Everything times out on its own.

## 9. Build order (cuts)

Each cut is a working app. Hardware stays mocked in the browser until cut 4.

| Cut | Builds | Done when |
|---|---|---|
| **1 · Inventory** (the current build; see the README) | Places, containers, floor plan, items, Ask, virtual hardware, console | *"Where is the cat food?"* → a spoken answer + the virtual hutch jewel breathes in your color |
| **2 · Quests** | Quests and steps, rewards (stars/XP/badges/family jar, parent OK), the kid screen, **a quest phone mocked in the browser**, remote assist | *Feed the cat* runs end to end in the browser |
| **3 · Kitchen** | Recipes, weekly dinner plan, shopping list, put-away station, gather/cooking mode, a kitchen terminal mock | Plan → shop → put away → cook with gather mode |
| **4 · Real hardware** | ESP32 nodes replace the virtual ones (same protocol, over MQTT); the first jewels on the real hutch | The real hutch lights up |
| **5 · AI** | An assistant using the hub's actions, photo inventory, recipe capture | *"Have the kids find the band-aids"* works |

The family feedback kit (§11) can run alongside cut 1. The budget is out of scope for now.

## 10. Parked (kept, not in v1)

- **Physical:** breadcrumb LED trail · hot/cold beeping · reward chest lock 🛒 · token dispenser 🛒 ·
  NFC cards 🛒 · load-cell bins 🛒 · thermal printer 🛒 · mic/listening nodes 🛒 · tag nodes ·
  under-cabinet dual-use lighting · door-sensor declutter hints.
- **Quests and rewards:** story questlines · seasonal events · kids giving quests · per-skill tracks
  beyond the basics.
- **Kitchen:** rotation templates · pan-size conversion · link/photo recipe pre-fill (later helpers).
- **Inventory:** insurance/warranty fields · seasonal homes and swap quests.
- **Budget:** the bridge and every budget link (planned groceries, eating out, reward costs,
  matching trips to bank charges). Out of scope for now.

## 11. Family feedback kit (restored from round 1)

- **Your wife:**
  - a 2-week **friction diary** (every "where is…?", "what's for dinner?", "we ran out of…"). These
    become the real test questions for Ask.
  - 8–10 **scenario cards**, with no screens shown.
  - **Top 3 must-haves + 1 never.**
  - **Which parts would actually be kept up**, and by whom.
  - **Jewel mounting** and looks.
- **Kids:**
  - the first-ever quest is **"Help design the quest board"**;
  - draw your quest board;
  - a reward wishlist;
  - pick your theme and phone character;
  - a **paper play-test** of *Feed the cat* with index cards;
  - "read vs. hear" a step.
- **Capture:** one feedback log (date · who · scenario · quote · insight · decision). Every design
  change cites a line from it.

## 12. Open questions (sorted by when they block)

- **During cut 1:** a floor-plan image to trace? · the project name (the folder is `hearth` until
  then).
- **Before cut 4 (real hardware):**
  - ESP32 variants and screen controllers;
  - jewel mounting style (your wife's input);
  - firmware: ESPHome first or custom.
- **Before cut 2:**
  - kids' ages and reading levels;
  - quest phone power (LiPo + charger, or docked/tethered first);
  - same stars per kid or scaled;
  - where the escalation toggles live;
  - snooze rules;
  - turn-rotation rules.
- **Before cut 3:** stores · in-store prices vs. receipts · dietary needs · a barcode scanner?
- **Later:** inventory order after the kitchen · insurance/warranty · cloud vs. local AI · co-op
  point split · kid themes.

**Check:** every ★ idea in the Appendix appears in this draft, either in a cut or under Parked.
