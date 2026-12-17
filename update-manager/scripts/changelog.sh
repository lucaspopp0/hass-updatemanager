#!/bin/bash

set -e

# Turns `git log --format=' * %h %s'` output into changelog markdown. "[bot] vX"
# commits become version headings.
format_log() {
    sed -E 's/.*\[bot\] (.+)/\n# \1/' \
        | sed -E 's| \* ([a-z0-9]+) (.+)| * [`\1`](https://github.com/lucaspopp0/hass-updatemanager/commit/\1) \2|'
}

if [[ -n "$VERSION_TAG" ]]; then
    echo "# ${VERSION_TAG}";
fi

if git rev-parse -q --verify MERGE_HEAD > /dev/null; then
    # A merge is in progress and the version bump will be committed with it, so
    # there's no trigger commit yet: the commits being merged are the entries for
    # this version, and HEAD is the previous release's bump commit.
    git log HEAD..MERGE_HEAD --format=' * %h %s' | format_log
    echo ""

    git log HEAD...v0.0.6492.0 --format=' * %h %s' | format_log
    exit 0
fi

git log HEAD~1...v0.0.6492.0 --format=' * %h %s' | format_log
