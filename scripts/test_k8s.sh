#!/bin/bash

MESSAGE_TCP='{\"version\":\"1.1\",\"host\":\"test-server\",\"short_message\":\"Hello over TCP\",\"timestamp\":1754651153.123,\"level\":6,\"facility\":\"test-app\"}'
MESSAGE_UDP='{\"version\":\"1.1\",\"host\":\"test-server\",\"short_message\":\"Hello over UDP\",\"timestamp\":1754651153.456,\"level\":6,\"facility\":\"test-app\"}'

namespace=${1:-"default"}


kubectl run gelf-test --rm -it --image=busybox --restart=Never -- sh -c \
"echo \"$MESSAGE_TCP\" | nc gelf-replayer.${namespace} 12201 && \
 echo \"$MESSAGE_UDP\" | nc -u -w1 gelf-replayer.${namespace} 12201"
