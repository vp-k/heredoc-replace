#!/bin/bash
arr=(1 2 3)
if [[ ${#arr[@]} -gt 1 ]]; then echo "${arr[0]}"; fi
