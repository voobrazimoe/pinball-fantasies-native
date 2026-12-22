#!/usr/bin/env python3
"""Add RecompLauncher-ready archives to a staged public release.

RecompLauncher picks the file for a player's PC by the system and processor in
its name and reads recomplauncher.json from the top of the archive (or the
AppImage's AppDir root). It doesn't install a bare .exe, so Windows gets a zip.

  stage/pinballfantasies.exe            -> PinballFantasies-Windows-x64.zip
  stage/PinballFantasies-x86_64.AppImage -> PinballFantasies-Linux-x64.tar.xz
  stage/PinballFantasies-arm64.zip      -> PinballFantasies-macOS-arm64.zip
  stage/PinballFantasies-x86_64.zip     -> PinballFantasies-macOS-x64.zip

The bare .exe and the AppImage stay for direct downloads; the two macOS zips
are renamed, with the manifest added beside the .app.
"""
import argparse
import os
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent.parent
MANIFEST = ROOT/'packaging/recomplauncher.json'
EPOCH = (1980, 1, 1, 0, 0, 0)


def zip_member(archive, name, data, mode=0o644):
    info = zipfile.ZipInfo(name, EPOCH)
    info.external_attr = (0o100000 | mode) << 16
    info.compress_type = zipfile.ZIP_DEFLATED
    archive.writestr(info, data)


def windows(stage):
    target = stage/'PinballFantasies-Windows-x64.zip'
    with zipfile.ZipFile(target, 'w') as archive:
        zip_member(archive, 'pinballfantasies.exe', (stage/'pinballfantasies.exe').read_bytes(), 0o755)
        zip_member(archive, 'README.txt', (ROOT/'packaging/README-windows.txt').read_bytes())
        zip_member(archive, 'Third-party-licenses.txt', (ROOT/'packaging/notices/Go-modules.txt').read_bytes())
        zip_member(archive, 'recomplauncher.json', MANIFEST.read_bytes())
    return target


def linux(stage, appimage_extract):
    target = stage/'PinballFantasies-Linux-x64.tar.xz'
    with tempfile.TemporaryDirectory() as scratch:
        if appimage_extract:
            shutil.copytree(appimage_extract, Path(scratch)/'squashfs-root', symlinks=True)
        else:
            subprocess.run([str((stage/'PinballFantasies-x86_64.AppImage').resolve()), '--appimage-extract'],
                           cwd=scratch, check=True, stdout=subprocess.DEVNULL)
        appdir = Path(scratch)/'squashfs-root'
        if not (appdir/'recomplauncher.json').is_file():
            shutil.copy2(MANIFEST, appdir/'recomplauncher.json')

        def normalize(info):
            info.uid = info.gid = 0
            info.uname = info.gname = ''
            info.mtime = 0
            return info
        with tarfile.open(target, 'w:xz') as archive:
            for path in sorted([appdir, *appdir.rglob('*')]):
                relative = path.relative_to(appdir)
                if str(relative) == '.':
                    continue
                archive.add(path, arcname=str(relative), recursive=False, filter=normalize)
    return target


def macos(stage, source, name):
    target = stage/name
    shutil.copy2(stage/source, target)
    # Append to the ditto zip so the signed .app's entries stay byte for byte.
    with zipfile.ZipFile(target, 'a') as archive:
        zip_member(archive, 'recomplauncher.json', MANIFEST.read_bytes())
    (stage/source).unlink()
    return target


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument('stage', type=Path)
    parser.add_argument('--appimage-extract', type=Path,
                        help='an already extracted AppDir (squashfs-root), for hosts that cannot run the AppImage')
    args = parser.parse_args()
    made = [windows(args.stage), linux(args.stage, args.appimage_extract),
            macos(args.stage, 'PinballFantasies-arm64.zip', 'PinballFantasies-macOS-arm64.zip'),
            macos(args.stage, 'PinballFantasies-x86_64.zip', 'PinballFantasies-macOS-x64.zip')]
    for path in made:
        print(f'{path.name}: {os.path.getsize(path)} bytes')


if __name__ == '__main__':
    main()
