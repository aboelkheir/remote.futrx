#!/usr/bin/env bash
set -euo pipefail
tool="$PWD/backend/internal/modules/container/service/image/odoo-review.sh"
sandbox=$(mktemp -d)
trap 'rm -rf "$sandbox"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
cd "$sandbox"
git init -q --bare -b main origin
git clone -q origin demo
cd demo
git config user.name Demo
git config user.email demo@example.invalid
echo base > file
git add file
git commit -qm base
git push -q origin main
if bash "$tool" submit forbidden; then exit 1; fi
bash "$tool" start task main
cd ../review-task
echo changes >>file
git add file
echo private >untracked
bash "$tool" submit review
test "$(git show origin/main:file)" = base
test "$(git show origin/review/task:file | tail -1)" = changes
! git cat-file -e origin/review/task:untracked 2>/dev/null
