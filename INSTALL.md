The Blessing of Iron v1.1.1-rc3 | Dawn of War IV Patch 2

This release candidate targets Steam build 27447005 on Windows x64 and Linux/Proton x64. Keep at least 3 GB free on the game drive. Close Dawn of War IV and let Steam finish all downloads and verification.

1. Check the ZIP against its matching SHA-256 file. Open a terminal in the download folder.
   Linux    sha256sum -c The-Blessing-of-Iron-v1.1.1-rc3-Build-27447005.zip.sha256
   Windows  Get-FileHash .\The-Blessing-of-Iron-v1.1.1-rc3-Build-27447005.zip -Algorithm SHA256
   On Windows, compare the result with the digest in the .sha256 file.
2. Extract the entire ZIP into a fresh folder outside the game. Keep patches/ beside both installers.
3. On Windows, open FerrumReclamation-Windows.exe. On Linux, run bash Iron-Hands.sh from the extracted folder.
4. Choose 2 to inspect the installation. Use 4 to select the DawnOfWar4 folder under steamapps/common if necessary.
5. Choose 1 to install or upgrade. Choose 2 again and confirm "Installed (9 of 9 modded bundles)" before starting the game in Steam.
6. To restore, close the game, choose 3 in this installer, then choose 2. Confirm "Original (0 of 9 modded bundles)".

Upgrading from v1.1.1-rc1 or v1.1.1-rc2? Choose 1 directly. The installer will update the six model bundles and retain the existing Patch 2 backups. Use this new installer for restoration after the upgrade.

Keep FerrumReclamation-Backup/27447005 and any older 27088309 folder. Steam may have updated only the Painter bundle. In that case you may see "Mixed (recognized files)" after a previous public installation. Choose 1 to complete the upgrade or 3 for stock. The installer copies an older original only when its full checksum matches Patch 2. It never uses the old Painter backup.

A newer Steam build triggers a warning. Installation and restoration still require both matching Patch 2 catalogue files and nine recognized bundles. Gameplay on a later build is unverified. If Steam changed the catalogue, wait for an updated installer. If a bundle or backup is unrecognized, preserve your backups and check for other modifications. Steam's file verification can replace modified game files. Never copy a previous Painter over the current one. Private IND01 installations and custom catalogues are unsupported.
