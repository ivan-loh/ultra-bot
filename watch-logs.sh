#!/bin/bash
echo "🤖 Ultra Telegram Bot - Log Monitor"
echo "=================================="
echo "Watching bot.log (auto-refreshes every 2 seconds)"
echo "Press Ctrl+C to exit"
echo ""

# Function to display logs with colors
show_logs() {
    if [ -f "bot.log" ]; then
        tail -20 bot.log | while read line; do
            case "$line" in
                *"📨 Command"*) echo -e "\033[1;34m$line\033[0m" ;;  # Blue for commands
                *"🎯"*) echo -e "\033[1;33m$line\033[0m" ;;          # Yellow for easter eggs
                *"✅"*) echo -e "\033[1;32m$line\033[0m" ;;          # Green for success
                *"❌"*) echo -e "\033[1;31m$line\033[0m" ;;          # Red for errors
                *"🤖 Bot authorized"*) echo -e "\033[1;35m$line\033[0m" ;; # Magenta for startup
                *) echo "$line" ;;                                    # Default for others
            esac
        done
    else
        echo "⏳ Waiting for bot.log to be created..."
    fi
}

# Initial display
show_logs

# Watch for changes
while true; do
    sleep 2
    clear
    echo "🤖 Ultra Telegram Bot - Log Monitor"
    echo "=================================="
    echo "Last updated: $(date)"
    echo ""
    show_logs
done