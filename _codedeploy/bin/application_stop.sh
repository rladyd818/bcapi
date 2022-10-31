#!/bin/bash

CONTAINER_NAME=bcapi
PRE_APP=$(docker ps --filter name=$CONTAINER_NAME -q)

docker stop "$PRE_APP"
docker rm "$PRE_APP"
