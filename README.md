<div align="center">
  <img src="media/lunz.png" alt="Logo" width="200">
  <dl>
    <dt><b>lunzen</b> <i>(verb; German regional slang, informal)</i></dt>
    <dd>to peek or glance secretly; to sneak a look</dd>
  </dl>
  <p>Stream your screen to the world, hidden from your taskbar and icon tray.</p>
</div>

# Why?
I built this project because a friend wanted to share his screen while keeping it hidden from anyone looking at the physical display. This is a re-write of the original C# project in Go.

# What I learned
- Running a go process with no terminal
- Loading a toml config into a struct using [BurntSushi/toml](github.com/BurntSushi/toml)

## TODO

### General
- [ ] Identify platform
- [ ] Capture screenshot and save to file
- [ ] Capture video and save to file
- [x] Read toml config
- [ ] Send images to server
- [ ] Send video to server 

### Windows
- [x] Run process in the background on windows

### MacOS
- [ ] Run process in the background

### Linux
- [ ] Run process in the background on linux

# License
This project is licensed under the MIT License – see the [LICENSE](LICENSE) file for details.

# About
Made with 🔎 by [aaronlyy](https://github.com/aaronlyy)
