#!/bin/bash

RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

# Base directory containing the subdirectories
BASE_DIR=$(pwd)

CURRENT_DAY=$(date +%d)

RESULT=$((${CURRENT_DAY#0}  * 2))

CNT=0

go clean -testcache 

echo "-----------------------"


# Find and sort subdirectories lexicographically, then iterate over them
find "$BASE_DIR" -mindepth 1 -maxdepth 1 -type d | sort | while IFS= read -r dir; do
  dir_name=$(basename "$dir")
   ((CNT++))
  # Change to the directory
  cd "$dir" || exit 1
  # Execute `go test ./`
    if go test ./ > /dev/null 2>&1; then
    echo "|$dir_name\t|${GREEN}SUCCESS${NC}\t|"
  else
    echo "|$dir_name\t|${RED}FAILED${NC}\t|"
  fi
  echo "-----------------------"


  if [ "$CNT" -eq $RESULT ]; then
    break
  fi

  # Return to the base directory
  cd "$BASE_DIR" || exit 1
done
