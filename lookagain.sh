#!/bin/bash

find -type f -name '*.sh' | sort -dr | rev | cut -d "/" -f1 | rev | cut -d "." -f1
