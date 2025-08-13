#!/bin/bash

app_name="emptyProStruct"

echo "Starting $app_name"

debug=0
cmd="./bin/${app_name} > /dev/null"
if [[ $debug -eq 1 ]]; then
    echo "Starting $app_name in debug mode"
    while true; do
        echo "Running in while"
        $cmd
        echo "exit code: $?"
        sleep 5
    done

else
    trap "echo signal received!; kill $(jobs -p); wait;" SIGINT SIGTERM SIGUSR2 SIGQUIT
    $cmd &
    wait
fi