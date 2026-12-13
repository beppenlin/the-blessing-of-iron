# Install or restore The Blessing of Iron v1.1.0

The package supports **Dawn of War IV, Steam build 27288060, x64**. Leave at least 3 GB free on the game drive. The release changes model appearance only.

## Install or upgrade

1. Close the game and let Steam finish any updates.
2. Download `The-Blessing-of-Iron-v1.1.0-Build-27288060.zip` and its matching `.zip.sha256` file from the [v1.1.0 release](https://github.com/beppenlin/the-blessing-of-iron/releases/tag/v1.1.0).
3. Compare the ZIP’s SHA-256 digest with the checksum file before extracting. On Linux, run `sha256sum -c The-Blessing-of-Iron-v1.1.0-Build-27288060.zip.sha256` in the download directory. On Windows, use `Get-FileHash .\The-Blessing-of-Iron-v1.1.0-Build-27288060.zip -Algorithm SHA256` in PowerShell.
4. Extract the full ZIP and keep the `patches/` directory beside the installer.
5. Open `FerrumReclamation-Windows.exe` on Windows x64, or run `bash Iron-Hands.sh` from the extracted directory on Linux/Proton x64.
6. Choose **1** to install or upgrade. Once the installer finishes, choose **2** and confirm **Installed (9 of 9 modded bundles)**. You can then open the game through Steam.

Use verified stock or a recognized public installation on build 27288060. A supported public v1.0.0 installation can upgrade directly. The installer refuses unknown or privately modified inputs. If automatic detection fails, open the game’s Steam page, choose **Manage → Browse local files**, then paste the DawnOfWar4 directory in option **4**.

## Check or restore

Choose **2** to check the installed state. To restore, close the game and choose **3**. The installer will check and restore the nine exact stock bundles. Keep `FerrumReclamation-Backup/27088309`. This folder holds the original, verified files used for restoration.

The ZIP includes the public patches, installer source, notices and release notes. The installer preserves player schemes and settings.
