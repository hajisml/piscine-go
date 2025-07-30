#!/bin/bash

curl 'https://learn.zone01kisumu.ke/assets/superhero/all.json' | jq --argjson hero_id "$HERO_ID" '.[] | select(.id == $hero_id) | .connections.relatives' | tr -d \"
