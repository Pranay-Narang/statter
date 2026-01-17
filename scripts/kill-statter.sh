#!/bin/bash
# Kill any running statter processes

echo "Looking for statter processes..."
PIDS=$(lsof -ti :8080)

if [ -z "$PIDS" ]; then
    echo "No statter processes found on port 8080"
else
    echo "Found statter process(es): $PIDS"
    kill -9 $PIDS
    echo "Killed all statter processes"
fi

# Also check for any statter binary processes
STATTER_PIDS=$(pgrep -f "statter")
if [ ! -z "$STATTER_PIDS" ]; then
    echo "Found additional statter processes: $STATTER_PIDS"
    kill -9 $STATTER_PIDS
    echo "Killed additional processes"
fi

echo "Done. Port 8080 should be free now."
