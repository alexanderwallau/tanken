#!/bin/sh
# Usage: TAG=v1.2.3 REVISION=<commit of the tag> .github/bump-formula.sh
# Replaces the stable url, or adds it if the formula is still HEAD-only.
set -eu
: "${TAG:?}" "${REVISION:?}"
export TAG REVISION
perl -i -ne '
  next if /^  url / .. /^      revision: /;
  print;
  if (/^  homepage /) {
    print qq(  url "https://github.com/alexanderwallau/tanken.git",\n);
    print qq(      tag:      "$ENV{TAG}",\n);
    print qq(      revision: "$ENV{REVISION}"\n);
  }
' Formula/tanken.rb
