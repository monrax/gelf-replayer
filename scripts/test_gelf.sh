#!/bin/bash

# Test script for GELF Replay
# This script sends sample GELF messages to the server

# Check if protocol is specified
if [ $# -lt 1 ]; then
    echo "Usage: $0 <protocol> [time_offset] [host] [port] [--keepalive]"
    echo "  protocol: tcp or udp (required)"
    echo "  time_offset: time offset for timestamps (default: 1H)"
    echo "  host: target host (default: localhost)"
    echo "  port: target port (default: 12201)"
    echo "  --keepalive: keepalive mode for TCP (sends all messages over single connection)"
    echo ""
    echo "Examples:"
    echo "  $0 tcp"
    echo "  $0 udp 2H localhost 12201"
    echo "  $0 tcp 30M remote-server 12202"
    echo "  $0 tcp 1H localhost 12201 --keepalive"
    exit 1
fi

protocol=${1}
time_offset=${2:-"1H"}
host=${3:-"localhost"}
port=${4:-12201}
keepalive=false

# Check for keepalive flag
if [[ "$1" == "--keepalive" ]] || [[ "$2" == "--keepalive" ]] || [[ "$3" == "--keepalive" ]] || [[ "$4" == "--keepalive" ]] || [[ "$5" == "--keepalive" ]]; then
    keepalive=true
    # Remove --keepalive from arguments
    args=()
    for arg in "$@"; do
        if [[ "$arg" != "--keepalive" ]]; then
            args+=("$arg")
        fi
    done
    set -- "${args[@]}"
    
    # Reassign variables after removing --keepalive
    protocol=${1}
    time_offset=${2:-"1H"}
    host=${3:-"localhost"}
    port=${4:-12201}
fi

# Validate protocol
if [ "$protocol" != "tcp" ] && [ "$protocol" != "udp" ]; then
    echo "Error: Protocol must be 'tcp' or 'udp', got '$protocol'"
    exit 1
fi

echo "Testing GELF Replay server on $protocol://$host:$port with timestamps from $time_offset..."

# Detect OS and calculate base timestamp from the time offset
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    base_timestamp=$(date -v-$time_offset +%s 2>/dev/null || date -v-1H +%s)
else
    # Linux and other Unix-like systems
    base_timestamp=$(date -d "$time_offset ago" +%s 2>/dev/null || date -d "1 hour ago" +%s)
fi

# Sample GELF message templates (without timestamps)
MESSAGE_TEMPLATES=(
    '{"version":"1.1","host":"test-server","short_message":"Application started","timestamp":%s,"level":6,"facility":"test-app"}'
    '{"version":"1.1","host":"test-server","short_message":"User login successful","timestamp":%s,"level":6,"facility":"auth"}'
    '{"version":"1.1","host":"test-server","short_message":"Database connection established","timestamp":%s,"level":6,"facility":"database"}'
    '{"version":"1.1","host":"test-server","short_message":"Warning: High memory usage","timestamp":%s,"level":4,"facility":"monitoring"}'
    '{"version":"1.1","host":"test-server","short_message":"Error: Connection timeout","timestamp":%s,"level":3,"facility":"network"}'
)

# Function to generate a GELF message with timestamp
generate_message() {
    local i=$1
    local base_timestamp=$2
    
    # Generate random milliseconds between 0 and 999
    local random_millis=$(grep -m1 -ao '[0-9]\{3\}' /dev/urandom | head -n1)
    
    # Calculate timestamp for this message (base + offset + random milliseconds)
    local timestamp=$(echo "$base_timestamp + $i + $random_millis / 1000" | bc -l)
    
    # Format timestamp to ensure exactly 3 decimal places
    local formatted_timestamp=$(printf "%.3f" "$timestamp")
    
    # Generate the message with the calculated timestamp
    local message=$(printf "${MESSAGE_TEMPLATES[$i]}" "$formatted_timestamp")
    
    echo "$message"
}

# Send each message
if [ "$protocol" = "tcp" ] && [ "$keepalive" = true ]; then
    # Keepalive mode: send all messages over a single TCP connection
    echo "Sending all messages over a single TCP connection..."
    
    # Prepare all messages in memory
    messages=""
    for i in "${!MESSAGE_TEMPLATES[@]}"; do
        # Generate message using the function
        message=$(generate_message $i $base_timestamp)
        
        echo "Preparing message $((i+1))..."
        
        # Add message to the in-memory buffer with newline separation
        if [ -z "$messages" ]; then
            messages="$message"
        else
            messages="$messages"$'\n'"$message"
        fi
    done
    
    # Send all messages over a single TCP connection
    echo "Sending all messages over TCP connection..."
    error_output=$(printf "%s\n" "$messages" | nc -w5 $host $port 2>&1)
    if [ $? -ne 0 ]; then
        echo "Error: Failed to connect to $host:$port (TCP)"
        if [ -n "$error_output" ]; then
            echo "Details: $error_output"
        fi
        echo "Make sure the server is running and listening on port $port"
        exit 1
    fi
    
    echo "Keepalive TCP session completed."
else
    # Standard mode: send each message individually
    for i in "${!MESSAGE_TEMPLATES[@]}"; do
        # Generate message using the function
        message=$(generate_message $i $base_timestamp)
        
        echo "Sending message $((i+1))..."
        
        # Send message using the specified protocol
        if [ "$protocol" = "tcp" ]; then
            error_output=$(echo "$message" | nc -w1 $host $port 2>&1)
            if [ $? -ne 0 ]; then
                echo "Error: Failed to connect to $host:$port (TCP)"
                if [ -n "$error_output" ]; then
                    echo "Details: $error_output"
                fi
                echo "Make sure the server is running and listening on port $port"
                exit 1
            fi
        else
            error_output=$(echo "$message" | nc -u -w1 $host $port 2>&1)
            if [ $? -ne 0 ]; then
                echo "Error: Failed to connect to $host:$port (UDP)"
                if [ -n "$error_output" ]; then
                    echo "Details: $error_output"
                fi
                echo "Make sure the server is running and listening on port $port"
                exit 1
            fi
        fi
        
        sleep 0.5
    done
fi

echo "Test completed. Check the logs directory for stored messages."

