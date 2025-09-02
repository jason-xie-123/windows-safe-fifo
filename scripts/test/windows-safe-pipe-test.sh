#!/bin/bash

OLD_PWD=$(pwd)
SHELL_FOLDER=$(
    cd "$(dirname "$0")" || exit
    pwd
)
cd "$SHELL_FOLDER" >/dev/null 2>&1 || exit

PIPE_NAME="safe-pipe-test"

read_func() {
    EXIT 1
    # COMMAND="\"$SHELL_FOLDER/safe-fifo-read.exe\" -fifo-path \"$(transfer_path_to_windows_with_escape "$FIFO_PATH")\""
    # if ! eval "$COMMAND"; then
    #     echo ""
    #     echo "[ERROR]: failed to exec safe-fifo-read"
    #     echo ""

    #     exit 1
    # fi
}

write_func() {
    local msg=$1
    COMMAND="\"$SHELL_FOLDER/safe-fifo-write.exe\" -fifo-path \"$(transfer_path_to_windows_with_escape "$FIFO_PATH")\" -action \"write\" -message \"$msg\""
    if ! eval "$COMMAND"; then
        echo ""
        echo "[ERROR]: failed to exec safe-fifo-write"
        echo ""

        exit 1
    fi
}

write_async() {
    CURRENT_INDEX=$1
    for i in {1..10}; do
        write_func "---- yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy: $CURRENT_INDEX -------- $i ------"
    done
}

close_fifo() {
    COMMAND="\"$SHELL_FOLDER/safe-fifo-write.exe\" -fifo-path \"$(transfer_path_to_windows_with_escape "$FIFO_PATH")\" -action \"exit\""
    if ! eval "$COMMAND"; then
        echo ""
        echo "[ERROR]: failed to exec safe-fifo-write"
        echo ""

        exit 1
    fi
}

read_func &

start_time_1=$(date +%s)

write_async 1 &
write_pid1=$!
write_async 2 &
write_pid2=$!
write_async 3 &
write_pid3=$!
write_async 4 &
write_pid4=$!
write_async 5 &
write_pid5=$!

wait $write_pid1 $write_pid2 $write_pid3 $write_pid4 $write_pid5

close_fifo

end_time_1=$(date +%s)
execution_time_1=$((end_time_1 - start_time_1))
echo ""
echo "----------------------------------------"
echo "Execution time [safe-fifo-test]: $execution_time_1 seconds"
echo "----------------------------------------"
echo ""

cd "$OLD_PWD" || exit >/dev/null 2>&1
