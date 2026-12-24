Task list

# Re-organise the sliders

what we have available so far are these controls, but they're not currently arranged like this.
Remember some are groups, and the groups are expandable and there is a toggle to unlink the sliders that are in the group.

- kde menus - opacity 
- kde menus & plasma menus - blur 
- kde menus & plasma menus - saturation
- other apps menus - opacity (kwin fx only, no blur request available)

What do you think is the best way to organise them? 
Maybe:

KDE apps & desktop
Opacity          _Affects menus only_
[---------|--]

Blur             _Affects menus and Plasma interface_
[---|--------]

Saturation       _Affects menus and Plasma interface_
[------|-----]

Other apps & software 
Opacity          _Affects menus only. Blur is unavailable via KWin._
[----------|-]

# Make every "effect" togglable

a user expects conceptual consistency in a ui, that's what makes it seem sensible and intuitive.

"Disabling" an effect shouldn't necessarily return it to _default_ settings, but rather to a _flat_ setting, i.e. so that the effect is either off or is imperceptible in a way that it seems to be off. 
E.g. the default setting for Saturation is actually 150% (1.5x), but if the user were to be a persnickety little bugger, they'd peer at the translucent menu and say "but i can SEE that the saturation is not the same!" and so they'd conclude that the developers are idiots and they'd fiddle around trying to determine how exactly to achieve saturation flatness.
"Off" should indeed be _off_, not _a default setting that a developer somewhere decided was a "sane default". 
We respect the user and we treat them as sensible enough to know what they want, despite maybe not being tech-savvy.

Toggle switches and their off values
kde menu opacity setting - off → opacity = 100% 
kde menu & plasma blur setting - off → blur & noise = 0 & 0 (not 0 & 1)
kde menu & plasma saturation setting - off → saturation = 1x/100%
other menu opacity setting - off → opacity = 100%
