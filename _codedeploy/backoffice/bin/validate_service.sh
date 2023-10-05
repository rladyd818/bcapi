#!/bin/bash

# Max waiting time to report the server is not available is 300s. (max_iternation * retry_interval)
max_iteration=60
retry_interval=5

for i in $(seq 1 $max_iteration)
do
  sleep $retry_interval
  # HEALTH CHECK
  curl localhost:8081/mafiama/alive/check/01rxMzNoOh93IXClzLEZR9R9PNDcVexK9sfqML4OvA01

  result=$?
  if [[ $result -eq 0 ]]
  then
    echo "Server is now available"
    break
  else
    echo "Still Waiting..."
  fi
done

if [[ $result -ne 0 ]]
then
  echo "All of the trials failed!!!"
fi

exit $result