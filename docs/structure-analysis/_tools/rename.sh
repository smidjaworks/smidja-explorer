#!/bin/bash
# usage: rename.sh <listfile>  lines: file|regex of decl line|identifier|NewName
export PATH="/c/Program Files/Go/bin:$PATH" GOARCH=amd64
G=${GOPLS:?set GOPLS to a gopls v0.24.0 or newer (the one on PATH, v0.8.0, cannot read this code)}
cd "${APP:?set APP to internal/app of a worktree at the commit to analyse}"
while IFS='|' read -r f re id new; do
  [ -z "$f" ] && continue; case "$f" in \#*) continue;; esac
  ln=$(LC_ALL=C.UTF-8 grep -nP "$re" "$f" | head -1 | cut -d: -f1)
  if [ -z "$ln" ]; then echo "NOTFOUND $f $re"; continue; fi
  line=$(sed -n "${ln}p" "$f")
  pre="${line%%$id*}"; col=$(( ${#pre} + 1 ))
  # tabs count as 1 byte: gopls columns are byte offsets (utf-8) 1-based
  out=$($G rename -d "$f:$ln:$col" "$new" 2>&1)
  rc=$?
  n=$(echo "$out" | grep -E "^\+[^+]" | wc -l)
  files=$(echo "$out" | grep -E "^\+\+\+ " | sed "s#.*[\\/]##" | sort -u | tr '\n' ' ')
  if [ $rc -ne 0 ]; then echo "FAIL $id->$new: $(echo "$out" | head -3 | tr '\n' ' ')"; else echo "OK   $f:$ln $id->$new lines=$n files: $files"; fi
done < "$1"
