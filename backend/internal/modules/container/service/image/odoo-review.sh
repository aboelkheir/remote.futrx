#!/usr/bin/env bash
# A worktree per task. Never rewrite an existing branch or merge into the base.
set -euo pipefail
fail() { echo "$*" >&2; exit 1; }
# Keep overrides local to this operation and this exact endpoint.
review_git() {
  local endpoint
  endpoint=$(git remote get-url origin)
  if [[ $endpoint =~ ^https://(git-codecommit\.[a-z0-9-]+\.amazonaws\.com)/v1/repos/ ]]; then
    git -c "credential.https://${BASH_REMATCH[1]}.useHttpPath=false" "$@"
  elif [[ $endpoint == https://github.com/* && -n ${GITHUB_TOKEN:-} ]]; then
    git -c credential.https://github.com.helper= -c 'credential.https://github.com.helper=!gh auth git-credential' "$@"
  else
    git "$@"
  fi
}
case "${1:-}" in
  start)
    [[ $# == 3 && $2 =~ ^[a-z0-9][a-z0-9_-]{0,62}$ ]] || fail "Usage: odoo-review start TASK BASE"
    git check-ref-format "refs/heads/$3" || fail "Invalid base"
    review_git fetch --no-tags origin "refs/heads/$3"
    root=$(git rev-parse --show-toplevel)
    dest="$(dirname "$root")/review-$2"
    [[ ! -e $dest && ! -L $dest ]] || fail "Task path exists"
    git worktree add -b "review/$2" "$dest" FETCH_HEAD
    printf '%s\n' "$dest"
    ;;
  submit)
    [[ $# == 2 && -n $2 ]] || fail "Usage: odoo-review submit MESSAGE"
    branch=$(git symbolic-ref --short HEAD)
    [[ $branch =~ ^review/[a-z0-9][a-z0-9_-]{0,62}$ ]] || fail "Only review branches may be submitted"
    if ! git diff --cached --quiet; then
      git diff --cached --check
      git -c user.name="$(git config user.name || echo 'Remote User')" \
          -c user.email="$(git config user.email || echo 'remote@localhost')" commit -m "$2"
    fi
    review_git push --set-upstream origin "HEAD:refs/heads/$branch"
    ;;
  *) fail "Expected start or submit" ;;
esac
