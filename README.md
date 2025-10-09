# VoiceLive 3 SYSEX Dump Utility

This performs a SYSEX dump of all presets on a TC-Helicon VoiceLive 3 (or VoiceLive 3 Extreme) device.

It is a _very_ quick'n'dirty utility that I wrote in the absence of proper support from TC-Helicon/MusicTribe.
The [VoiceSupport 2](https://www.tcelectronic.com/product.html?modelCode=0726-ABI) utility that is
supposed to do this is in an absolutely shambolic state, not working on Windows 11 for the majority of
users, and MusicTribe have no interest in fixing it, or even responding to complaints.

You'll need a `gcc` compiler (see [MSYS2](https://www.msys2.org/) for Windows) to build the MIDI libraries that this utility depends
on (thanks to the authors of these!), and you might need to set the `CGO_ENABLED=1` environment variable.

If you want it to work with a differently-named device (or a different version of VoiceLive device), adjust
the `DeviceID` and `DeviceName` in the code accordingly, and rebuild. Other values may need changed, but
I don't have other VoiceLive devices to test with.
