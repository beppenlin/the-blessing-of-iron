# Install or restore The Blessing of Iron v1.0.0

The package supports **Dawn of War IV, Steam build 27209568, x64**. Leave about 2 GB free on the game drive. The release changes model appearance only.

## Install or upgrade

1. Close the game and let Steam finish any updates.
2. Download `The-Blessing-of-Iron-v1.0.0.zip` and its matching `.zip.sha256` file from the [v1.0.0 release](https://github.com/beppenlin/the-blessing-of-iron/releases/tag/v1.0.0).
3. Compare the ZIP’s SHA-256 digest with the checksum file before extracting. On Linux, run `sha256sum -c The-Blessing-of-Iron-v1.0.0.zip.sha256` in the download directory. On Windows, use `Get-FileHash .\The-Blessing-of-Iron-v1.0.0.zip -Algorithm SHA256` in PowerShell.
4. Extract the full ZIP and keep the `patches/` directory beside the installer.
5. Open `FerrumReclamation-Windows.exe` on Windows x64, or run `bash Iron-Hands.sh` from the extracted directory on Linux/Proton x64.
6. Choose **1**. Wait for **Installed (6 of 6 modded bundles)**, then open the game through Steam.

The installer recognises the exact sealed RC10 bundles as the installed v1.0.0 content. A compatible earlier build can be upgraded directly on supported Steam files. If automatic detection fails, open the game’s Steam page, choose **Manage → Browse local files**, then paste the DawnOfWar4 directory in option **4**.

## Check or restore

Choose **2** to check the installed state. To restore, close the game and choose **3**. The installer will check and restore the six exact stock bundles. Keep `FerrumReclamation-Backup/27088309`. The backup directory name reflects the original supported bundle set reused on Steam build 27209568.

The Linux installer and the Windows installer under Wine were checked for clean installation, compatible upgrade, and exact stock restoration. Gameplay was accepted on Linux/Proton. Native Windows gameplay and multiplayer remain unverified.
