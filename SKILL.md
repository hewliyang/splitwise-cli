---
name: splitwise-cli
description: Manage Splitwise expenses, groups, friends, and balances from the command line. Use when the user wants to interact with Splitwise — view balances, create or split expenses, manage groups, list friends, or check notifications.
---

# Splitwise CLI

A Go CLI that covers the entire Splitwise API v3.0.

## Setup

### Get an API key

1. Go to [https://secure.splitwise.com/apps](https://secure.splitwise.com/apps) and log in
2. Register an application (any name, callback URL `http://localhost`)
3. Generate an API key on the app details page

### Build

```bash
cd /Users/m1a1/Developer/splitwise-cli
go build -o splitwise-cli .
```

### Authenticate

```bash
# Save key to ~/.splitwise-cli
./splitwise-cli auth <api-key>

# Or use env var
export SPLITWISE_API_KEY=<api-key>
```

## Commands

All commands support `--json` for raw JSON output.

### User
```bash
./splitwise-cli me                             # Current user info
./splitwise-cli user <id>                      # Lookup user by ID
./splitwise-cli update-user <id> key=value ... # Update user fields
```

### Groups
```bash
./splitwise-cli groups                         # List all groups
./splitwise-cli group <id>                     # Group details + member balances + debts
./splitwise-cli create-group "Name" --type trip --simplify
./splitwise-cli delete-group <id>
./splitwise-cli restore-group <id>
./splitwise-cli add-to-group <group_id> --user-id <uid>
./splitwise-cli add-to-group <group_id> --email a@b.com --first Ada --last Lovelace
./splitwise-cli remove-from-group <group_id> <user_id>
```

### Friends
```bash
./splitwise-cli friends                        # List friends with balances
./splitwise-cli friend <id>                    # Friend details
./splitwise-cli add-friend email@example.com --first Ada --last Lovelace
./splitwise-cli delete-friend <id>
```

### Expenses
```bash
./splitwise-cli expenses --group <id> --limit 20 --after 2024-01-01
./splitwise-cli expense <id>                   # Full expense details with shares

# Equal split (you pay)
./splitwise-cli create-expense --desc "Dinner" --cost 60 --group <id> --split-equally --currency SGD

# Custom shares — anyone can be the payer via paid_share
# Format: --user <user_id>:<paid_share>:<owed_share>
./splitwise-cli create-expense --desc "Groceries" --cost 50 --group <id> \
  --user 111:50:25 \
  --user 222:0:25

./splitwise-cli update-expense <id> --cost 75 --desc "Updated description"
./splitwise-cli delete-expense <id>
./splitwise-cli restore-expense <id>
```

### Comments
```bash
./splitwise-cli comments <expense_id>
./splitwise-cli create-comment <expense_id> "message here"
./splitwise-cli delete-comment <comment_id>
```

### Notifications
```bash
./splitwise-cli notifications --limit 10
./splitwise-cli notifications --after 2024-06-01T00:00:00Z
```

### Other
```bash
./splitwise-cli currencies                     # All supported currency codes
./splitwise-cli categories                     # Expense categories (use subcategory IDs when creating)
./splitwise-cli balances                       # Overall balances across all friends
./splitwise-cli balances --group <id>          # Balances within a specific group
```

## Notes

- Monetary amounts are strings with 2 decimal places (e.g. `"25.00"`)
- Some endpoints return 200 even on failure — the CLI checks `success` / `errors` fields automatically
- User arrays in the API use flattened format `users__{index}__{property}` — the CLI handles this via `--user` flags
- `--split-equally` assumes the authenticated user is the payer; use `--user` flags to set a different payer
- The API key is a Bearer token for your personal account — treat it like a password
