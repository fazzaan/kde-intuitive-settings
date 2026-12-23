
### Primary intentions
- make KDE settings intuitive, not based on KCM  
- make Plasma Status & Notification panels intuitive too  

### Internal intentions
#### Intuitive KDE settings panels
- bring related settings together, pulling from disparate locations  
  - transparency & blur - unified panel that exposes the settings for all aspects of transparency & blur in the system, synchronises them for ease, and provides the option to control them independently too. Also contains a Plasma theme override mode that creates user-space override theme files which the transparency & blur settings can modify.  

### Intuitive Plasma Status & Notifications panels




## Project status
### KDE settings
- transparency & blur settings collation and synchronisation
  - Runtime D-Bus discovery (probe / introspect)
  - Atomic KConfig read/write (kwinrc, breezerc)
  - Live Breeze reload via org.kde.Breeze.Style.reparseConfiguration
  - Unified single-setting get/set with KCMPath metadata
  - Linked slider math and apply (blur, opacity_menu)
