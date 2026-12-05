# The Blessing of Iron

> The flesh is weak.

An unofficial Iron Hands visual conversion for Warhammer 40,000: Dawn of War IV, developed by the brothers of Clan Raukaan command. Bionic limbs, fitted weapon grips and a consistent mechanical appearance across the supported squads and their wargear upgrades.

## Releases

**[Official releases](https://github.com/beppenlin/the-blessing-of-iron/releases)**

This is the maintainer-controlled distribution repository. Preview builds are cumulative; each new release contains the previous accepted units. Nexus Mods is planned for the polished public releases.

RC5 is the first planned GitHub preview. It targets Steam build **27144697**. The download is being prepared; use the Releases page for published versions.

### Current coverage (RC5)

- **Intercessors:** standard, auto and stalker bolt rifles, auxiliary grenade launcher combinations and Sergeant melee kits.
- **Eradicators:** standard and heavy melta rifles, including Sergeants.
- **Assault Intercessors:** foot and jump-pack models, including Sergeants with chainsword, thunder hammer or power sword kits.

124 modified meshes. All eight Assault model families cover LOD0–LOD5. Previously accepted Intercessor and Eradicator models are retained. The standard bolt-rifle Intercessors use native explicit LOD2 meshes, which the default gameplay selector bypasses. No gameplay or balance changes. Your Painter scheme supplies the colours.

## Install / update

1. Close Dawn of War IV and let Steam finish updating.
2. Download the compatible release ZIP from Releases and extract the entire archive. Keep the patches folder beside the installer.
3. **Windows x64:** open `FerrumReclamation-Windows.exe`. **Linux / Proton x64:** run `bash Iron-Hands.sh` in the extracted folder.
4. Choose **1** to install or upgrade. Wait for the installer to report all six bundles installed, then launch the game normally.

No separate mod manager, Forge, Python or Unity installation is required. A compatible prior release does not need to be removed first.

To check the installation, choose **2**. To return to the original game models, close the game and choose **3**. Keep the original backup directory. Full instructions are in the ZIP.

## File integrity and transparency

Download only from this repository's Releases page rather than third-party reuploads. Each release has a SHA-256 checksum. Compare the downloaded ZIP against the corresponding checksum before running it.

The installer source and third-party software notices are available here for inspection. The ZIP contains stock-dependent patches, not complete game bundles. The installer checks the game build, catalogue and target file hashes, preserves original backups and verifies its output. It does not need an internet connection to apply the local patches.

RC5 passed 29 Linux installer checks and 13 Windows installer commands under Wine on isolated copies of the game files, plus owner-reported skirmish acceptance on Linux/Proton. Native Windows gameplay and multiplayer remain unverified. Checksums establish file identity, not a guarantee of malware-free software.

Please report issues with the Steam build, unit, wargear, model-quality setting and a screenshot if possible.

## Credits

- LT Proharr Vrashk, original bionic-arm design through Iron Hands Forge.
- Ancient Tyrron Kaelvor, Raukaan paint scheme used during testing and help with testing.
- Reclusiarch Ferrum Æternum of Clan Raukaan, direction and field acceptance.
- Mesh adaptation, installer development and verification were AI-assisted.

Unofficial fan modification; not affiliated with or endorsed by Games Workshop, King Art or the game's publishers. All third-party assets and trademarks remain subject to their respective rights. Software notices apply to their respective components; this repository does not grant a blanket licence to redistribute game-derived assets.

**For Medusa. For the Gorgon. For the Tenth.**
