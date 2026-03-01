# splitwise-cli

A command-line interface for [Splitwise](https://www.splitwise.com) — manage expenses, groups, friends, and balances from your terminal.

Covers the entire [Splitwise API v3.0](https://dev.splitwise.com/).

## Installation

### Quick install

**macOS / Linux:**

```bash
curl -sSL https://raw.githubusercontent.com/hewliyang/splitwise-cli/main/install.sh | bash
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/hewliyang/splitwise-cli/main/install.ps1 | iex
```

### Build from source

```bash
git clone https://github.com/hewliyang/splitwise-cli.git
cd splitwise-cli
go build -o splitwise-cli .
```

## Setup

### 1. Get your API key

1. Go to [https://secure.splitwise.com/apps](https://secure.splitwise.com/apps) and log in
2. Click **Register your application** (name it anything, callback URL can be `http://localhost`)
3. On the app details page, click **Generate API Key**
4. Copy the key

### 2. Authenticate

```bash
# Option A: save to ~/.splitwise-cli
./splitwise-cli auth <your-api-key>

# Option B: environment variable
export SPLITWISE_API_KEY=<your-api-key>
```

## Usage

```
splitwise-cli <command> [args...] [--json]
```

### User

```bash
splitwise-cli me                           # Show current user
splitwise-cli user <id>                    # Show user by ID
splitwise-cli update-user <id> k=v ...     # Update user fields
```

### Groups

```bash
splitwise-cli groups                       # List all groups
splitwise-cli group <id>                   # Show group details + balances
splitwise-cli create-group "Trip" --type trip --simplify
splitwise-cli delete-group <id>
splitwise-cli restore-group <id>
splitwise-cli add-to-group <gid> --user-id <uid>
splitwise-cli add-to-group <gid> --email a@b.com --first Ada --last Lovelace
splitwise-cli remove-from-group <gid> <uid>
```

### Friends

```bash
splitwise-cli friends                      # List all friends
splitwise-cli friend <id>                  # Show friend details
splitwise-cli add-friend a@b.com --first Ada --last Lovelace
splitwise-cli delete-friend <id>
```

### Expenses

```bash
splitwise-cli expenses                     # List recent expenses
splitwise-cli expenses --group <id> --limit 10 --after 2024-01-01
splitwise-cli expense <id>                 # Show expense details

# Create expense — split equally in a group (you pay)
splitwise-cli create-expense --desc "Dinner" --cost 60 --group 123 --split-equally --currency SGD

# Create expense — custom shares (anyone can be the payer)
splitwise-cli create-expense --desc "Groceries" --cost 50 --group 123 \
  --user 111:50:25 \
  --user 222:0:25
# format: --user <user_id>:<paid_share>:<owed_share>

splitwise-cli update-expense <id> --cost 75 --desc "Updated"
splitwise-cli delete-expense <id>
splitwise-cli restore-expense <id>
```

### Comments

```bash
splitwise-cli comments <expense_id>
splitwise-cli create-comment <expense_id> "Does this include tax?"
splitwise-cli delete-comment <id>
```

### Notifications

```bash
splitwise-cli notifications --limit 10
splitwise-cli notifications --after 2024-06-01T00:00:00Z
```

### Other

```bash
splitwise-cli currencies                   # List supported currencies
splitwise-cli categories                   # List expense categories
splitwise-cli balances                     # Show who owes whom across all friends
splitwise-cli balances --group <id>        # Show balances within a group
```

### JSON output

Append `--json` to any command for raw JSON (useful for piping to `jq`):

```bash
splitwise-cli friends --json | jq '.[].email'
splitwise-cli expenses --group 123 --json
```

## API Coverage

| Endpoint | Command |
|----------|---------|
| `GET /get_current_user` | `me` |
| `GET /get_user/{id}` | `user` |
| `POST /update_user/{id}` | `update-user` |
| `GET /get_groups` | `groups` |
| `GET /get_group/{id}` | `group` |
| `POST /create_group` | `create-group` |
| `POST /delete_group/{id}` | `delete-group` |
| `POST /undelete_group/{id}` | `restore-group` |
| `POST /add_user_to_group` | `add-to-group` |
| `POST /remove_user_from_group` | `remove-from-group` |
| `GET /get_friends` | `friends` |
| `GET /get_friend/{id}` | `friend` |
| `POST /create_friend` | `add-friend` |
| `POST /delete_friend/{id}` | `delete-friend` |
| `GET /get_expenses` | `expenses` |
| `GET /get_expense/{id}` | `expense` |
| `POST /create_expense` | `create-expense` |
| `POST /update_expense/{id}` | `update-expense` |
| `POST /delete_expense/{id}` | `delete-expense` |
| `POST /undelete_expense/{id}` | `restore-expense` |
| `GET /get_comments` | `comments` |
| `POST /create_comment` | `create-comment` |
| `POST /delete_comment/{id}` | `delete-comment` |
| `GET /get_notifications` | `notifications` |
| `GET /get_currencies` | `currencies` |
| `GET /get_categories` | `categories` |

## License

MIT
