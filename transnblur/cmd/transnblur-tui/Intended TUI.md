MENUS EXPANDED VERSION
======================
transnblur — Translucency & Blur

# Native Blur & Translucency
_Modern, native KDE menus and windows can be translucent and blurred:_
_(Items rendered inside KWin surfaces)_

❯ [x] Menus, Apps, Plasma ▾ Blur        ████░░░░░░░░░░░░░░░░  21%   [linked]
                          ├─ strength   ████░░░░░░░░░░░░░░░░   4/15
                          └─ noise      ███████████████░░░░░  11/14

  [x] Menus, Apps, Plasma - Saturation  ██░░│░░░░░░░░░░░░░░░  55% (0.55x, │=1x)

  [x] Menus only          - Opacity     ██░░░░░░░░░░░░░░░░░░  14%

  ℹ️ Linked group: Window Management → Desktop Effects → Blur (strength + inverse noise)
     Applied linked   KDE - Apps only     - Menu Blur 21%


# Legacy Translucency
_Some windows and legacy menus can be translucent, but cannot be blurred:_ 
_(Top-level KWin surfaces themselves)_

  [x] Menus only          ▾  Opacity    ██████████████████░░  90%  [linked - All]
                          ├─ Dropdowns  ██████████████████░░  90%
                          ├─ Popups     ██████████████████░░  90%
                          ├─ Comboboxes ██████████████████░░  90%
                          └─ Torn-offs  ██████████████████░░  90%

  [x] Windows & dialogues ▾  Opacity    ████████████████████ 100%  [unlinked - press i to link]
                          ├─ Active     ████████████████████ 100%
                          ├─ Inactive   ████████████████████ 100%
                          ├─ Moving     ███████████████████░  95%
                          └─ Dialogues  ██████████████████░░  90%


↑/↓ move  ←/→ adjust  ctrl+←/→ fine(1)  shift+←/→ jump  ctrl+shift+←/→ snap

enter expand  e toggle effect  i independent  r revert  d defaults  q quit

================================================================================================

MENUS COLLAPSED VERSION 
(note: "Legacy → Windows & dialogues" is expanded and unlinked by default, and prevents the user from lowering Active window opacity below 95% unless they type the phrase "This is a stupid thing to do and if I can't see the window then I will fix it in kwinrc in a TTY.")
=======================
transnblur — Translucency & Blur

# Native Blur & Translucency
_Modern, native KDE menus and windows can be translucent and blurred:_
_(Items rendered inside KWin surfaces)_

❯ [x] Menus, Apps, Plasma ▸ Blur        ████░░░░░░░░░░░░░░░░  21%   [linked]

  [x] Menus, Apps, Plasma - Saturation  ██░░│░░░░░░░░░░░░░░░  55% (0.55x, │=1x)

  [x] Menus only          - Opacity     ██░░░░░░░░░░░░░░░░░░  14%

  ℹ️ Linked group: Window Management → Desktop Effects → Blur (strength + inverse noise)
     Applied linked   KDE - Apps only     - Menu Blur 21%


# Legacy Translucency
_Some windows and legacy menus can be translucent, but cannot be blurred:_ 
_(Top-level KWin surfaces themselves)_

  [x] Menus only          ▸  Opacity    ██████████████████░░  90%  [linked - All]

  [x] Windows & dialogues ▾  Opacity    ████████████████████ 100%  [unlinked - press i to link]
                          ├─ Active     ████████████████████ 100%
                          ├─ Inactive   ████████████████████ 100%
                          ├─ Moving     ███████████████████░  95%
                          └─ Dialogues  ██████████████████░░  90%


↑/↓ move  ←/→ adjust  ctrl+←/→ fine(1)  shift+←/→ jump  ctrl+shift+←/→ snap

enter expand  e toggle effect  i independent  r revert  d defaults  q quit

