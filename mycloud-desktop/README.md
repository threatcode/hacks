# myCloud Desktop Post-Image Configuration

Scripts for re-establishing myCloud Desktop configuration after restoring from a disk image or cloning a Mac.

## Usage

Run the post-image script after restoring a Mac from a disk image:

```bash
bash "/Applications/myCloud Desktop/macosx/myCloud Desktop-post-image.sh"
```

Or deploy from this repository:

```bash
sudo cp post-image.sh "/Applications/myCloud Desktop/macosx/myCloud Desktop-post-image.sh"
bash "/Applications/myCloud Desktop/macosx/myCloud Desktop-post-image.sh"
```

## What It Does

1. **Launch Agent** — Reloads the launchd agent for auto-start on login
2. **Login Item** — Ensures myCloud Desktop is registered as a login item
3. **Finder Extension** — Re-registers the Finder extension with `pluginkit`
4. **Permissions** — Fixes executable permissions on key binaries

## Enabling the Finder Extension

The script registers the extension, but it must be enabled manually:

### Via System Settings
1. Open **System Settings**
2. Go to **Privacy & Security** → **Extensions** → **Added Extensions**
3. Find **myCloud Desktop** and enable the Finder extension

### Via Command Line
```bash
pluginkit -e use -i ch.swisscom.mycloud.desktop.client.mac.finder
```

## Verification

Check if the extension is registered:
```bash
pluginkit -m | grep mycloud
```

A `-` prefix means disabled, `+` means enabled.