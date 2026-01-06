#!/bin/bash
set -e

# Cleanup previous test
rm -rf ~/helix-test
rm -rf ~/helix-upstream
mkdir -p ~/helix-test
mkdir -p ~/helix-test/web

# Copy artifacts
# Note: Ensure helix-cli is built and web/dist exists
cp helix-cli ~/helix-test/
cp -r web/dist ~/helix-test/web/

# 1. Setup Mock Upstream
mkdir -p ~/helix-upstream
cp -r /Users/amujuru.kiriti/go-foundation-v2/. ~/helix-upstream
cd ~/helix-upstream
# Remove any existing git tracking to start fresh
rm -rf .git
git init
git add .
git commit -m "Initial boilerplate"

# 2. Setup Local Service (Helix Test)
cd ~/helix-test
git init
git remote add upstream ~/helix-upstream
git fetch upstream
git checkout -b master upstream/master

# 3. Create Drift in Local Service (Conflict 1: Makefile)
echo "" >> Makefile
echo "# Helix Test Customization" >> Makefile
echo "PROTO_BRANCH = v1" >> Makefile
git add Makefile

# 4. Create Drift in Local Service (Conflict 2: README.md)
echo "" >> README.md
echo "Start of local service documentation" >> README.md
git add README.md

git commit -m "Local customizations"

# 5. Update Upstream (Conflict 1: Makefile)
cd ~/helix-upstream
echo "BOILERPLATE_UPDATE=true" >> Makefile
git add Makefile

# 6. Update Upstream (Conflict 2: README.md)
echo "Start of boilerplate documentation v2" >> README.md
git add README.md

git commit -m "Boilerplate update v2"

echo "Test environment ready in ~/helix-test with 2 conflicting files."

