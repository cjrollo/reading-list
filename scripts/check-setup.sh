#!/bin/bash
# Checks that this computer has what the reading list app needs, and suggests
# the best fix for anything missing. It only looks: it never installs anything.
#
# Usage: ./scripts/check-setup.sh
# Exit status: 0 when everything required is ready, 1 when something is missing.
#
# Written for the bash 3.2 that ships with macOS, so it needs nothing installed.

set -u
cd "$(dirname "$0")/.." || exit 1

MIN_DISK_GB=10
problems=0
suggestions=0

if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  GREEN=$'\033[32m'; RED=$'\033[31m'; YELLOW=$'\033[33m'; BOLD=$'\033[1m'; OFF=$'\033[0m'
else
  GREEN=''; RED=''; YELLOW=''; BOLD=''; OFF=''
fi

ok()      { printf '%s[ok]%s      %s\n' "$GREEN" "$OFF" "$1"; }
missing() { problems=$((problems + 1)); printf '%s[missing]%s %s\n' "$RED" "$OFF" "$1"; shift; fix "$@"; }
advise()  { suggestions=$((suggestions + 1)); printf '%s[optional]%s %s\n' "$YELLOW" "$OFF" "$1"; shift; fix "$@"; }
fix()     { local line; for line in "$@"; do printf '            %s\n' "$line"; done; }
have()    { command -v "$1" >/dev/null 2>&1; }

# Reads one setting from .env without running the file as a script.
env_setting() {
  [ -f .env ] || return 0
  sed -n "s/^[[:space:]]*$1=//p" .env | tail -n 1 | tr -d "\"'\r"
}

os="$(uname -s)"
arch="$(uname -m)"
printf '%sReading list setup check%s (%s, %s)\n\n' "$BOLD" "$OFF" "$os" "$arch"

# --- Homebrew --------------------------------------------------------------
# Only suggested: the app runs without it. It is the easiest way to install the
# rest on a Mac, and it picks the version for the Mac's processor.
brew_ready=no
if [ "$os" = Darwin ]; then
  if [ "$arch" = arm64 ]; then brew_path=/opt/homebrew/bin/brew; else brew_path=/usr/local/bin/brew; fi
  if [ -x "$brew_path" ] && brew_version="$("$brew_path" --version 2>/dev/null)"; then
    brew_ready=yes
    if [ "$(command -v brew)" = "$brew_path" ]; then
      ok "$(printf '%s\n' "$brew_version" | sed -n 1p)"
    else
      advise "Homebrew is installed, but Terminal doesn't use it" \
        "Run these one at a time, then open a new Terminal window:" \
        "  echo 'eval \"\$($brew_path shellenv)\"' >> ~/.zprofile" \
        "  eval \"\$($brew_path shellenv)\""
    fi
  else
    if have brew; then
      brew_problem="Homebrew is installed, but not the version for this Mac's processor ($arch): $(command -v brew)"
    else
      brew_problem="Homebrew is not installed. It is the easiest way to install and update the tools below."
    fi
    advise "$brew_problem" \
      "Run these one at a time, then open a new Terminal window:" \
      "  /bin/bash -c \"\$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)\"" \
      "  echo 'eval \"\$($brew_path shellenv)\"' >> ~/.zprofile"
  fi
fi

# --- Git -------------------------------------------------------------------
# On a Mac without Apple's tools, /usr/bin/git exists but only opens an
# installer window, so ask xcode-select before running it.
git_ready=no
if have git; then
  git_ready=yes
  if [ "$os" = Darwin ] && [ "$(command -v git)" = /usr/bin/git ] && ! xcode-select -p >/dev/null 2>&1; then
    git_ready=no
  fi
fi
if [ "$git_ready" = yes ]; then
  ok "$(git --version)"
  if [ -n "$(git config user.name 2>/dev/null)" ] && [ -n "$(git config user.email 2>/dev/null)" ]; then
    ok "Git knows your name and email"
  else
    missing "Git doesn't know your name and email, so it can't save changes" \
      "Run: git config --global user.name \"Your Name\"" \
      "Run: git config --global user.email \"you@example.com\"" \
      "GitHub can give you a private address: https://github.com/settings/emails"
  fi
elif [ "$os" = Darwin ]; then
  missing "Git is not installed" \
    "Best option: Apple's command line tools, which include Git." \
    "Run: xcode-select --install"
else
  missing "Git is not installed" \
    "Best option: your system's package manager. On Debian or Ubuntu:" \
    "Run: sudo apt install git"
fi

# --- Docker ----------------------------------------------------------------
docker_running=no
if [ "$os" != Darwin ]; then
  start_docker=("Run: sudo systemctl start docker")
elif docker desktop version >/dev/null 2>&1; then
  start_docker=("Run: docker desktop start" "Or, if that fails: open -a Docker")
  update_docker="Run: docker desktop update"
else
  start_docker=("Run: open -a Docker" "Then wait until Docker Desktop says it is running.")
  update_docker="Run: open -a Docker, then choose Settings, then Software updates."
fi
if have docker; then
  ok "$(docker --version)"
  if docker info >/dev/null 2>&1; then
    docker_running=yes
    ok "Docker is running"
  else
    missing "Docker is installed but not running" \
      "${start_docker[@]}"
  fi
  if docker compose version >/dev/null 2>&1; then
    ok "$(docker compose version)"
  elif [ "$os" != Darwin ]; then
    missing "Docker Compose is not available" \
      "Run: sudo apt install docker-compose-plugin" \
      "Other systems: https://docs.docker.com/compose/install/linux/"
  else
    missing "Docker Compose is not available" \
      "Best option: update Docker Desktop, which includes it." \
      "$update_docker" \
      "Or, if you installed it with Homebrew: brew upgrade --cask docker-desktop"
  fi
elif [ "$os" = Darwin ] && [ -d /Applications/Docker.app ]; then
  missing "Docker Desktop is installed but hasn't finished setting up" \
    "Run: open -a Docker" \
    "Follow its first-run steps, then open a new Terminal window."
elif [ "$os" = Darwin ]; then
  if [ "$arch" = arm64 ]; then
    chip=arm64
  else
    chip=amd64
  fi
  if [ "$brew_ready" = yes ]; then
    missing "Docker Desktop is not installed" \
      "Run: brew install --cask docker-desktop" \
      "Then run: open -a Docker" \
      "Follow its first-run steps, then open a new Terminal window."
  else
    missing "Docker Desktop is not installed" \
      "Best option: install Homebrew, as shown above, and run this check again." \
      "Or use Docker's own installer. Run these one at a time:" \
      "  curl -L -o ~/Downloads/Docker.dmg https://desktop.docker.com/mac/main/$chip/Docker.dmg" \
      "  sudo hdiutil attach ~/Downloads/Docker.dmg" \
      "  sudo /Volumes/Docker/Docker.app/Contents/MacOS/install" \
      "  sudo hdiutil detach /Volumes/Docker" \
      "  open -a Docker" \
      "Follow its first-run steps, then open a new Terminal window." \
      "Without commands: https://docs.docker.com/desktop/setup/install/mac-install/"
  fi
else
  missing "Docker is not installed" \
    "Best option: Docker's install script. Run these one at a time:" \
    "  curl -fsSL https://get.docker.com -o get-docker.sh" \
    "  sudo sh get-docker.sh" \
    "Other ways: https://docs.docker.com/engine/install/"
fi

# --- GitHub ----------------------------------------------------------------
# A tool built for another processor is found, but can't run.
gh_runs=no
if gh --version >/dev/null 2>&1; then gh_runs=yes; fi
if have gh && [ "$gh_runs" = no ] && [ "$os" = Darwin ]; then
  missing "GitHub's command line tool is installed but can't run: $(command -v gh)" \
    "It was probably built for another kind of processor than this Mac's ($arch)."
  if [ "$brew_ready" = no ]; then fix "First install Homebrew, as shown above."; fi
  fix "Install the right version. Run these one at a time:" \
    "  eval \"\$($brew_path shellenv)\"" \
    "  brew install gh" \
    "  hash -r" \
    "  gh auth login" \
    "If it still can't run, this shows where the old copy is: which -a gh"
elif [ "$gh_runs" = yes ]; then
  if gh auth status --hostname github.com >/dev/null 2>&1; then
    ok "Signed in to GitHub"
  else
    missing "GitHub's command line tool is installed but not signed in" "Run: gh auth login"
  fi
elif [ "$os" != Darwin ]; then
  missing "GitHub's command line tool is not installed, so sending code to GitHub may fail" \
    "On Debian or Ubuntu:" "Run: sudo apt install gh" "Then run: gh auth login" \
    "Other systems: https://github.com/cli/cli/blob/trunk/docs/install_linux.md"
elif [ "$brew_ready" = yes ]; then
  missing "GitHub's command line tool is not installed, so sending code to GitHub may fail" \
    "Run: brew install gh" "Then run: gh auth login"
else
  missing "GitHub's command line tool is not installed, so sending code to GitHub may fail" \
    "Best option: install Homebrew, as shown above. Then run these one at a time:" \
    "  brew install gh" \
    "  gh auth login" \
    "Without Homebrew: https://github.com/cli/cli/releases/latest"
fi

# --- Port ------------------------------------------------------------------
port="$(env_setting WEB_PORT)"
port="${port:-8080}"
app_running=no
if [ "$docker_running" = yes ] && [ -n "$(docker compose ps -q web 2>/dev/null)" ]; then
  app_running=yes
fi
if [ "$app_running" = yes ]; then
  ok "The app is already running, on port $port"
elif have lsof; then
  user_of_port="$(lsof -nP -iTCP:"$port" -sTCP:LISTEN 2>/dev/null | awk 'NR==2 {print $1 " (process " $2 ")"}')"
  if [ -z "$user_of_port" ]; then
    ok "Port $port is free"
  else
    new_port=8090
    while [ "$new_port" = "$port" ] || lsof -nP -iTCP:"$new_port" -sTCP:LISTEN >/dev/null 2>&1; do
      new_port=$((new_port + 1))
      [ "$new_port" -lt 8190 ] || break
    done
    if [ "$os" = Darwin ]; then in_place="-i ''"; else in_place="-i"; fi
    port_fix=("Best option: give the app another port. Run:")
    [ -f .env ] || port_fix+=("  cp -n .env.example .env")
    port_fix+=("  sed $in_place 's/^WEB_PORT=.*/WEB_PORT=$new_port/' .env")
    missing "Port $port is already used by $user_of_port" "${port_fix[@]}"
  fi
fi

# --- Disk space ------------------------------------------------------------
free_gb="$(df -Pk . | awk 'NR==2 {print int($4 / 1048576)}')"
if [ "$free_gb" -ge "$MIN_DISK_GB" ]; then
  ok "$free_gb GB of disk space is free"
else
  missing "Only $free_gb GB of disk space is free, and the app needs about $MIN_DISK_GB GB to build" \
    "If you have used Docker before, see what it takes up: docker system df" \
    "Then remove its unused build files: docker builder prune" \
    "On a Mac, also look in System Settings, under General, then Storage."
fi

# --- Optional settings -----------------------------------------------------
if [ -n "$(env_setting GOOGLE_BOOKS_API_KEY)" ]; then
  ok "A Google Books key is set"
else
  if [ "$os" = Darwin ]; then open_page="open"; edit="open -e"; else open_page="xdg-open"; edit="nano"; fi
  key_fix=("To get a key, run: $open_page https://console.cloud.google.com/apis/credentials")
  [ -f .env ] || key_fix+=("To create the settings file, run: cp -n .env.example .env")
  key_fix+=("To add the key after GOOGLE_BOOKS_API_KEY=, run: $edit .env"
    "All the steps: docs/user-guide.md, under \"Add a Google Books key\"")
  advise "No Google Books key yet. The app works without it, with more gaps in book details." \
    "${key_fix[@]}"
fi

echo
if [ "$problems" -eq 0 ]; then
  printf '%sEverything required is ready.%s Start the app with: ./scripts/start.sh\n' "$BOLD" "$OFF"
  exit 0
fi
if [ "$problems" -eq 1 ]; then count="1 thing needs"; else count="$problems things need"; fi
printf '%s%s attention.%s Fix the items marked [missing], then run this check again.\n' "$BOLD" "$count" "$OFF"
exit 1
