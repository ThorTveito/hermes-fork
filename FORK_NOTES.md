# Fork Preparation Notes

This document describes the changes made to prepare this repository as a public fork.

## Changes Made

### 1. Git History Rebased
- Removed all previous git history (120+ commits)
- Created a single initial commit to prevent exposure of any sensitive information in commit history
- New commit: "Initial commit - Fork of Hermes CLI tool with sensitive information removed"

### 2. Sensitive Information Removed

#### README.md
- Added fork notice at the top explaining this is a snapshot from contract work
- Removed organization-specific Azure Portal URLs containing application IDs
- Replaced actual tenant/client ID examples with placeholders
- Changed domain example from `smint.no` to `example.com`
- Made description more generic (removed organization-specific reference)

#### configs/groups.json
- Replaced all organization-specific group mappings with example templates
- Removed actual Microsoft 365 group IDs
- Removed actual group names and position mappings

### 3. Files Already Protected by .gitignore
The following sensitive file types were already excluded by `.gitignore`:
- `.env` and `secrets.env` files (Azure credentials)
- `*.log` files
- `*.ps1` PowerShell scripts
- `*batch*.json` files
- `output/*` directory contents

## Next Steps

To use this repository with your own GitHub account:

1. Create a new repository on your GitHub account
2. Add your GitHub repository as a remote:
   ```bash
   git remote add origin https://github.com/YOUR_USERNAME/hermes.git
   ```
3. Push the code:
   ```bash
   git push -u origin master
   ```

## Configuration Required

To use this tool, you'll need to:
1. Create your own Azure App Registration
2. Create a `secrets.env` file with your credentials (see README.md)
3. Update `configs/groups.json` with your organization's group mappings
4. Provide a CSV file with applicant data in the expected format
