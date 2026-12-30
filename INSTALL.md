# The Blessing of Iron v1.1.1 · Installation and recovery

Dawn of War IV Patch 2, Steam build 27447005. Windows x64 and Linux/Proton x64.

**Already running v1.1.1-rc3?** All nine game patches are identical. No reinstall is needed. The v1.1.1 installer will show **Installed (9 of 9 modded bundles)** and can restore your existing backups.

## Install or upgrade

1. Close Dawn of War IV. Let Steam finish downloads and file verification. Allow at least 3 GB free on the game drive.
2. Download `The-Blessing-of-Iron-v1.1.1-Build-27447005.zip` and its matching `.zip.sha256` from the release assets. GitHub’s automatic source archives lack the required patches.
3. Verify the download using the commands below. If the hashes differ, discard the download and fetch both files again.
4. Extract the entire ZIP into a fresh folder outside the game. Keep `patches/` beside both installers.
5. On Windows, open `FerrumReclamation-Windows.exe`. On Linux, run `bash Iron-Hands.sh` from the extracted folder.
6. Choose **2** to inspect the installation. If needed, use **4** to select the **DawnOfWar4** folder under **steamapps/common**.
7. Choose **1** to install or upgrade. Choose **2** again and confirm **Installed (9 of 9 modded bundles)** before launching the game through Steam.

## Verify the ZIP

Open a terminal in your download folder. On Windows, compare the SHA-256 printed by PowerShell with the hash in the matching checksum file.

```powershell
Get-FileHash .\The-Blessing-of-Iron-v1.1.1-Build-27447005.zip -Algorithm SHA256
Get-Content .\The-Blessing-of-Iron-v1.1.1-Build-27447005.zip.sha256
```

On Linux, this checks the ZIP against the downloaded checksum.

```sh
sha256sum -c The-Blessing-of-Iron-v1.1.1-Build-27447005.zip.sha256
```

## Upgrades and recovery

- **v1.1.1-rc1 or v1.1.1-rc2** can upgrade directly with option **1**. The installer updates the six model bundles and keeps your Patch 2 backups.
- **Earlier stable releases** may show **Mixed (recognized files)** after Steam replaces the Painter bundle. Use **1** to complete the upgrade. The installer reuses older originals only when their checksums match Patch 2.
- Keep `FerrumReclamation-Backup/27447005` and any previous `27088309` folder. Never copy an older Painter bundle over Patch 2.
- **To restore**, close the game and use **3** in the v1.1.1 installer. Choose **2** and confirm **Original (0 of 9 modded bundles)**.

## Compatibility

A newer Steam build triggers a warning. Both catalogue files must still match Patch 2 and the installer must recognize all nine bundles. If the catalogue has changed, wait for a compatible release. If a bundle or backup is unrecognized, keep your backups and check for other modifications. Steam file verification can replace modified files. Custom catalogues and private IND01 installations are unsupported.
