package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/tabwriter"

	"splitwise-cli/client"
)

var jsonOutput bool

func Execute() error {
	args := os.Args[1:]
	if len(args) == 0 {
		printUsage()
		return nil
	}

	// Global flags
	for i, a := range args {
		if a == "--json" || a == "-j" {
			jsonOutput = true
			args = append(args[:i], args[i+1:]...)
			break
		}
	}

	cmd := args[0]
	args = args[1:]

	switch cmd {
	case "auth":
		return cmdAuth(args)
	case "me", "whoami":
		return cmdMe()
	case "user":
		return cmdUser(args)
	case "update-user":
		return cmdUpdateUser(args)
	case "groups", "ls-groups":
		return cmdGroups()
	case "group":
		return cmdGroup(args)
	case "create-group":
		return cmdCreateGroup(args)
	case "delete-group":
		return cmdDeleteGroup(args)
	case "restore-group":
		return cmdRestoreGroup(args)
	case "add-to-group":
		return cmdAddToGroup(args)
	case "remove-from-group":
		return cmdRemoveFromGroup(args)
	case "friends", "ls-friends":
		return cmdFriends()
	case "friend":
		return cmdFriend(args)
	case "add-friend":
		return cmdAddFriend(args)
	case "delete-friend":
		return cmdDeleteFriend(args)
	case "expenses", "ls-expenses":
		return cmdExpenses(args)
	case "expense":
		return cmdExpense(args)
	case "create-expense":
		return cmdCreateExpense(args)
	case "update-expense":
		return cmdUpdateExpense(args)
	case "delete-expense":
		return cmdDeleteExpense(args)
	case "restore-expense":
		return cmdRestoreExpense(args)
	case "comments":
		return cmdComments(args)
	case "create-comment":
		return cmdCreateComment(args)
	case "delete-comment":
		return cmdDeleteComment(args)
	case "notifications":
		return cmdNotifications(args)
	case "currencies":
		return cmdCurrencies()
	case "categories":
		return cmdCategories()
	case "balances":
		return cmdBalances(args)
	case "help", "--help", "-h":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command: %s\nRun 'splitwise-cli help' for usage", cmd)
	}
}

func printUsage() {
	fmt.Print(`splitwise-cli — Splitwise from the command line

USAGE:
  splitwise-cli <command> [args...] [--json]

AUTH:
  auth <api-key>           Save API key to ~/.splitwise-cli

USER:
  me                       Show current user
  user <id>                Show user by ID
  update-user <id> <k=v>.. Update user fields (first_name, last_name, email, etc.)

GROUPS:
  groups                   List all groups
  group <id>               Show group details
  create-group <name> [--type home|trip|couple|other] [--simplify]
  delete-group <id>        Delete a group
  restore-group <id>       Restore a deleted group
  add-to-group <group_id> --user-id <id> | --email <e> --first <n> --last <n>
  remove-from-group <group_id> <user_id>

FRIENDS:
  friends                  List all friends
  friend <id>              Show friend details
  add-friend <email> [--first <name>] [--last <name>]
  delete-friend <id>       Delete a friendship

EXPENSES:
  expenses [--group <id>] [--friend <id>] [--after <date>] [--before <date>]
           [--limit <n>] [--offset <n>]
  expense <id>             Show expense details
  create-expense --desc <d> --cost <c> --group <id> [--split-equally]
                 [--currency <code>] [--category <id>] [--date <d>]
                 [--user <uid>:<paid>:<owed>]...
  update-expense <id> [same flags as create-expense]
  delete-expense <id>      Delete an expense
  restore-expense <id>     Restore a deleted expense

COMMENTS:
  comments <expense_id>              List comments
  create-comment <expense_id> <msg>  Add a comment
  delete-comment <id>                Delete a comment

NOTIFICATIONS:
  notifications [--after <datetime>] [--limit <n>]

OTHER:
  currencies               List supported currencies
  categories               List expense categories
  balances [--group <id>]   Show who owes whom

FLAGS:
  --json, -j               Output raw JSON

ENVIRONMENT:
  SPLITWISE_API_KEY        API key (overrides ~/.splitwise-cli)
`)
}

// Helper to output JSON or return
func outputJSON(v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid integer: %s\n", s)
		os.Exit(1)
	}
	return n
}

func flagVal(args []string, flags ...string) (string, []string) {
	for _, flag := range flags {
		for i, a := range args {
			if a == flag && i+1 < len(args) {
				val := args[i+1]
				rest := append(args[:i], args[i+2:]...)
				return val, rest
			}
			if strings.HasPrefix(a, flag+"=") {
				val := a[len(flag)+1:]
				rest := append(args[:i], args[i+1:]...)
				return val, rest
			}
		}
	}
	return "", args
}

func hasFlag(args []string, flags ...string) (bool, []string) {
	for _, flag := range flags {
		for i, a := range args {
			if a == flag {
				return true, append(args[:i], args[i+1:]...)
			}
		}
	}
	return false, args
}

// ---------- Command implementations ----------

func cmdAuth(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli auth <api-key>")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Join(home, ".splitwise-cli")
	if err := os.WriteFile(path, []byte(args[0]+"\n"), 0600); err != nil {
		return err
	}
	fmt.Printf("✓ API key saved to %s\n", path)
	return nil
}

func cmdMe() error {
	c, err := client.New()
	if err != nil {
		return err
	}
	u, err := c.GetCurrentUser()
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(u)
	}
	fmt.Printf("👤 %s\n", u.DisplayName())
	fmt.Printf("   ID:       %d\n", u.ID)
	fmt.Printf("   Email:    %s\n", u.Email)
	fmt.Printf("   Currency: %s\n", u.DefaultCurrency)
	fmt.Printf("   Locale:   %s\n", u.Locale)
	if u.CountryCode != "" {
		fmt.Printf("   Country:  %s\n", u.CountryCode)
	}
	fmt.Printf("   Unread:   %d notifications\n", u.NotificationsCount)
	return nil
}

func cmdUser(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli user <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	u, err := c.GetUser(mustAtoi(args[0]))
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(u)
	}
	fmt.Printf("👤 %s (ID: %d)\n", u.DisplayName(), u.ID)
	fmt.Printf("   Email:  %s\n", u.Email)
	fmt.Printf("   Status: %s\n", u.RegistrationStatus)
	return nil
}

func cmdUpdateUser(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: splitwise-cli update-user <id> key=value ...")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	id := mustAtoi(args[0])
	fields := make(map[string]string)
	for _, a := range args[1:] {
		parts := strings.SplitN(a, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid field: %s (expected key=value)", a)
		}
		fields[parts[0]] = parts[1]
	}
	u, err := c.UpdateUser(id, fields)
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(u)
	}
	fmt.Printf("✓ Updated user %s (ID: %d)\n", u.DisplayName(), u.ID)
	return nil
}

func cmdGroups() error {
	c, err := client.New()
	if err != nil {
		return err
	}
	groups, err := c.GetGroups()
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(groups)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "ID\tNAME\tTYPE\tMEMBERS\tSIMPLIFY\n")
	for _, g := range groups {
		if g.ID == 0 {
			continue
		}
		gt := "—"
		if g.GroupType != nil {
			gt = *g.GroupType
		}
		names := make([]string, 0, len(g.Members))
		for _, m := range g.Members {
			names = append(names, m.FirstName)
		}
		simp := "no"
		if g.SimplifyByDefault {
			simp = "yes"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", g.ID, g.Name, gt, strings.Join(names, ", "), simp)
	}
	w.Flush()
	return nil
}

func cmdGroup(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli group <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	g, err := c.GetGroup(mustAtoi(args[0]))
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(g)
	}
	gt := "—"
	if g.GroupType != nil {
		gt = *g.GroupType
	}
	fmt.Printf("📁 %s (ID: %d)\n", g.Name, g.ID)
	fmt.Printf("   Type: %s | Simplify: %v\n", gt, g.SimplifyByDefault)
	fmt.Printf("   Updated: %s\n", g.UpdatedAt[:10])
	if g.InviteLink != "" {
		fmt.Printf("   Invite:  %s\n", g.InviteLink)
	}
	fmt.Println()

	// Members with balances
	fmt.Println("   Members:")
	for _, m := range g.Members {
		balStr := ""
		for _, b := range m.Balance {
			if b.Amount != "0.0" && b.Amount != "0" && b.Amount != "0.00" {
				balStr += fmt.Sprintf(" %s %s", b.Amount, b.CurrencyCode)
			}
		}
		if balStr == "" {
			balStr = " settled"
		}
		fmt.Printf("     %-20s (ID: %d) %s\n", m.DisplayName(), m.ID, balStr)
	}

	// Simplified debts
	if len(g.SimplifiedDebts) > 0 {
		fmt.Println()
		fmt.Println("   Simplified debts:")
		idName := make(map[int]string)
		for _, m := range g.Members {
			idName[m.ID] = m.DisplayName()
		}
		for _, d := range g.SimplifiedDebts {
			fmt.Printf("     %s → %s: %s %s\n", idName[d.From], idName[d.To], d.Amount, d.CurrencyCode)
		}
	}
	return nil
}

func cmdCreateGroup(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli create-group <name> [--type home|trip|couple|other] [--simplify]")
	}
	name := args[0]
	args = args[1:]

	groupType, args := flagVal(args, "--type", "-t")
	simplify, _ := hasFlag(args, "--simplify", "-s")

	payload := map[string]interface{}{
		"name": name,
	}
	if groupType != "" {
		payload["group_type"] = groupType
	}
	if simplify {
		payload["simplify_by_default"] = true
	}

	c, err := client.New()
	if err != nil {
		return err
	}
	g, err := c.CreateGroup(payload)
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(g)
	}
	fmt.Printf("✓ Created group \"%s\" (ID: %d)\n", g.Name, g.ID)
	return nil
}

func cmdDeleteGroup(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli delete-group <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	id := mustAtoi(args[0])
	if err := c.DeleteGroup(id); err != nil {
		return err
	}
	fmt.Printf("✓ Deleted group %d\n", id)
	return nil
}

func cmdRestoreGroup(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli restore-group <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	id := mustAtoi(args[0])
	if err := c.UndeleteGroup(id); err != nil {
		return err
	}
	fmt.Printf("✓ Restored group %d\n", id)
	return nil
}

func cmdAddToGroup(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli add-to-group <group_id> --user-id <id> | --email <e> --first <n> --last <n>")
	}
	groupID := mustAtoi(args[0])
	args = args[1:]

	userID, args := flagVal(args, "--user-id", "--uid")
	email, args := flagVal(args, "--email", "-e")
	first, args := flagVal(args, "--first", "-f")
	last, _ := flagVal(args, "--last", "-l")

	payload := map[string]interface{}{
		"group_id": groupID,
	}
	if userID != "" {
		payload["user_id"] = mustAtoi(userID)
	} else {
		payload["email"] = email
		payload["first_name"] = first
		payload["last_name"] = last
	}

	c, err := client.New()
	if err != nil {
		return err
	}
	if err := c.AddUserToGroup(payload); err != nil {
		return err
	}
	fmt.Printf("✓ Added user to group %d\n", groupID)
	return nil
}

func cmdRemoveFromGroup(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: splitwise-cli remove-from-group <group_id> <user_id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	if err := c.RemoveUserFromGroup(mustAtoi(args[0]), mustAtoi(args[1])); err != nil {
		return err
	}
	fmt.Printf("✓ Removed user %s from group %s\n", args[1], args[0])
	return nil
}

func cmdFriends() error {
	c, err := client.New()
	if err != nil {
		return err
	}
	friends, err := c.GetFriends()
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(friends)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "ID\tNAME\tEMAIL\tBALANCE\n")
	for _, f := range friends {
		bals := []string{}
		for _, b := range f.Balance {
			if b.Amount != "0.0" && b.Amount != "0" && b.Amount != "0.00" {
				bals = append(bals, b.Amount+" "+b.CurrencyCode)
			}
		}
		balStr := "settled"
		if len(bals) > 0 {
			balStr = strings.Join(bals, ", ")
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", f.ID, f.DisplayName(), f.Email, balStr)
	}
	w.Flush()
	return nil
}

func cmdFriend(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli friend <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	f, err := c.GetFriend(mustAtoi(args[0]))
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(f)
	}
	fmt.Printf("👤 %s (ID: %d)\n", f.DisplayName(), f.ID)
	fmt.Printf("   Email: %s\n", f.Email)
	fmt.Printf("   Status: %s\n", f.RegistrationStatus)
	if len(f.Balance) > 0 {
		fmt.Println("   Balance:")
		for _, b := range f.Balance {
			if b.Amount != "0.0" && b.Amount != "0" && b.Amount != "0.00" {
				fmt.Printf("     %s %s\n", b.Amount, b.CurrencyCode)
			}
		}
	}
	if len(f.Groups) > 0 {
		fmt.Println("   Groups:")
		for _, g := range f.Groups {
			bals := []string{}
			for _, b := range g.Balance {
				if b.Amount != "0.0" && b.Amount != "0" && b.Amount != "0.00" {
					bals = append(bals, b.Amount+" "+b.CurrencyCode)
				}
			}
			if len(bals) > 0 {
				fmt.Printf("     Group %d: %s\n", g.GroupID, strings.Join(bals, ", "))
			}
		}
	}
	return nil
}

func cmdAddFriend(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli add-friend <email> [--first <name>] [--last <name>]")
	}
	email := args[0]
	args = args[1:]
	first, args := flagVal(args, "--first", "-f")
	last, _ := flagVal(args, "--last", "-l")

	c, err := client.New()
	if err != nil {
		return err
	}
	f, err := c.CreateFriend(email, first, last)
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(f)
	}
	fmt.Printf("✓ Added friend %s (ID: %d)\n", f.DisplayName(), f.ID)
	return nil
}

func cmdDeleteFriend(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli delete-friend <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	id := mustAtoi(args[0])
	if err := c.DeleteFriend(id); err != nil {
		return err
	}
	fmt.Printf("✓ Deleted friend %d\n", id)
	return nil
}

func cmdExpenses(args []string) error {
	groupID, args := flagVal(args, "--group", "-g")
	friendID, args := flagVal(args, "--friend")
	after, args := flagVal(args, "--after", "--dated-after")
	before, args := flagVal(args, "--before", "--dated-before")
	updatedAfter, args := flagVal(args, "--updated-after")
	updatedBefore, args := flagVal(args, "--updated-before")
	limit, args := flagVal(args, "--limit", "-n")
	offset, _ := flagVal(args, "--offset")

	if limit == "" {
		limit = "20"
	}

	c, err := client.New()
	if err != nil {
		return err
	}
	expenses, err := c.GetExpenses(client.GetExpensesParams{
		GroupID:       groupID,
		FriendID:      friendID,
		DatedAfter:    after,
		DatedBefore:   before,
		UpdatedAfter:  updatedAfter,
		UpdatedBefore: updatedBefore,
		Limit:         limit,
		Offset:        offset,
	})
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(expenses)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "ID\tDATE\tDESCRIPTION\tCOST\tCURRENCY\tPAYMENT\n")
	for _, e := range expenses {
		if e.DeletedAt != nil {
			continue
		}
		date := ""
		if len(e.Date) >= 10 {
			date = e.Date[:10]
		}
		pmt := ""
		if e.Payment {
			pmt = "💸"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", e.ID, date, e.Description, e.Cost, e.CurrencyCode, pmt)
	}
	w.Flush()
	return nil
}

func cmdExpense(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli expense <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	e, err := c.GetExpense(mustAtoi(args[0]))
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(e)
	}
	fmt.Printf("💰 %s (ID: %d)\n", e.Description, e.ID)
	fmt.Printf("   Cost: %s %s\n", e.Cost, e.CurrencyCode)
	if len(e.Date) >= 10 {
		fmt.Printf("   Date: %s\n", e.Date[:10])
	}
	if e.Category != nil {
		fmt.Printf("   Category: %s\n", e.Category.Name)
	}
	if e.Details != nil && *e.Details != "" {
		fmt.Printf("   Notes: %s\n", *e.Details)
	}
	if e.GroupID != nil {
		fmt.Printf("   Group ID: %d\n", *e.GroupID)
	}
	if e.Payment {
		fmt.Println("   Type: Payment")
	}
	if e.Repeats {
		fmt.Printf("   Repeats: %s\n", e.RepeatInterval)
	}
	fmt.Println()
	fmt.Println("   Shares:")
	for _, s := range e.Users {
		name := fmt.Sprintf("User %d", s.UserID)
		if s.User != nil {
			name = s.User.DisplayName()
		}
		fmt.Printf("     %-20s paid: %s  owed: %s  net: %s\n", name, s.PaidShare, s.OwedShare, s.NetBalance)
	}

	if len(e.Repayments) > 0 {
		fmt.Println()
		fmt.Println("   Repayments:")
		for _, r := range e.Repayments {
			fmt.Printf("     User %d → User %d: %s\n", r.From, r.To, r.Amount)
		}
	}
	if len(e.Comments) > 0 {
		fmt.Println()
		fmt.Println("   Comments:")
		for _, cm := range e.Comments {
			who := "System"
			if cm.User != nil {
				who = cm.User.DisplayName()
			}
			fmt.Printf("     [%s] %s: %s\n", cm.CreatedAt[:10], who, stripHTML(cm.Content))
		}
	}
	return nil
}

func cmdCreateExpense(args []string) error {
	desc, args := flagVal(args, "--desc", "--description", "-d")
	cost, args := flagVal(args, "--cost", "-c")
	groupID, args := flagVal(args, "--group", "-g")
	currency, args := flagVal(args, "--currency", "--cur")
	catID, args := flagVal(args, "--category", "--cat")
	date, args := flagVal(args, "--date")
	splitEqually, args := hasFlag(args, "--split-equally", "--equal")
	repeat, args := flagVal(args, "--repeat")

	if desc == "" || cost == "" {
		return fmt.Errorf("usage: splitwise-cli create-expense --desc <d> --cost <c> --group <id> [--split-equally] [--user <uid>:<paid>:<owed>]...")
	}

	payload := map[string]interface{}{
		"description": desc,
		"cost":        cost,
	}
	if groupID != "" {
		payload["group_id"] = mustAtoi(groupID)
	} else {
		payload["group_id"] = 0
	}
	if currency != "" {
		payload["currency_code"] = currency
	}
	if catID != "" {
		payload["category_id"] = mustAtoi(catID)
	}
	if date != "" {
		payload["date"] = date
	}
	if repeat != "" {
		payload["repeat_interval"] = repeat
	}
	if splitEqually {
		payload["split_equally"] = true
	} else {
		// Parse --user flags: uid:paid:owed
		for i := 0; i < len(args); i++ {
			if args[i] == "--user" || args[i] == "-u" {
				if i+1 >= len(args) {
					return fmt.Errorf("--user requires value in format uid:paid:owed")
				}
				parts := strings.Split(args[i+1], ":")
				if len(parts) != 3 {
					return fmt.Errorf("--user value must be uid:paid:owed, got: %s", args[i+1])
				}
				idx := 0
				for {
					key := fmt.Sprintf("users__%d__user_id", idx)
					if _, exists := payload[key]; !exists {
						break
					}
					idx++
				}
				payload[fmt.Sprintf("users__%d__user_id", idx)] = mustAtoi(parts[0])
				payload[fmt.Sprintf("users__%d__paid_share", idx)] = parts[1]
				payload[fmt.Sprintf("users__%d__owed_share", idx)] = parts[2]
				i++ // skip value
			}
		}
	}

	c, err := client.New()
	if err != nil {
		return err
	}
	expenses, err := c.CreateExpense(payload)
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(expenses)
	}
	if len(expenses) > 0 {
		fmt.Printf("✓ Created expense \"%s\" — %s %s (ID: %d)\n", expenses[0].Description, expenses[0].Cost, expenses[0].CurrencyCode, expenses[0].ID)
	}
	return nil
}

func cmdUpdateExpense(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli update-expense <id> [--desc <d>] [--cost <c>] [--group <id>] ...")
	}
	id := mustAtoi(args[0])
	args = args[1:]

	desc, args := flagVal(args, "--desc", "--description", "-d")
	cost, args := flagVal(args, "--cost", "-c")
	groupID, args := flagVal(args, "--group", "-g")
	currency, args := flagVal(args, "--currency", "--cur")
	catID, args := flagVal(args, "--category", "--cat")
	date, _ := flagVal(args, "--date")

	payload := map[string]interface{}{}
	if desc != "" {
		payload["description"] = desc
	}
	if cost != "" {
		payload["cost"] = cost
	}
	if groupID != "" {
		payload["group_id"] = mustAtoi(groupID)
	}
	if currency != "" {
		payload["currency_code"] = currency
	}
	if catID != "" {
		payload["category_id"] = mustAtoi(catID)
	}
	if date != "" {
		payload["date"] = date
	}

	c, err := client.New()
	if err != nil {
		return err
	}
	expenses, err := c.UpdateExpense(id, payload)
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(expenses)
	}
	if len(expenses) > 0 {
		fmt.Printf("✓ Updated expense %d — \"%s\" %s %s\n", expenses[0].ID, expenses[0].Description, expenses[0].Cost, expenses[0].CurrencyCode)
	}
	return nil
}

func cmdDeleteExpense(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli delete-expense <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	id := mustAtoi(args[0])
	if err := c.DeleteExpense(id); err != nil {
		return err
	}
	fmt.Printf("✓ Deleted expense %d\n", id)
	return nil
}

func cmdRestoreExpense(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli restore-expense <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	id := mustAtoi(args[0])
	if err := c.UndeleteExpense(id); err != nil {
		return err
	}
	fmt.Printf("✓ Restored expense %d\n", id)
	return nil
}

func cmdComments(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli comments <expense_id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	comments, err := c.GetComments(mustAtoi(args[0]))
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(comments)
	}
	if len(comments) == 0 {
		fmt.Println("No comments.")
		return nil
	}
	for _, cm := range comments {
		who := "System"
		if cm.User != nil {
			who = cm.User.DisplayName()
		}
		del := ""
		if cm.DeletedAt != nil {
			del = " [deleted]"
		}
		fmt.Printf("[%s] (ID: %d) %s: %s%s\n", cm.CreatedAt[:10], cm.ID, who, stripHTML(cm.Content), del)
	}
	return nil
}

func cmdCreateComment(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: splitwise-cli create-comment <expense_id> <message>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	cm, err := c.CreateComment(mustAtoi(args[0]), strings.Join(args[1:], " "))
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(cm)
	}
	fmt.Printf("✓ Comment added (ID: %d)\n", cm.ID)
	return nil
}

func cmdDeleteComment(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: splitwise-cli delete-comment <id>")
	}
	c, err := client.New()
	if err != nil {
		return err
	}
	cm, err := c.DeleteComment(mustAtoi(args[0]))
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(cm)
	}
	fmt.Printf("✓ Deleted comment %d\n", cm.ID)
	return nil
}

func cmdNotifications(args []string) error {
	after, args := flagVal(args, "--after", "--updated-after")
	limit, _ := flagVal(args, "--limit", "-n")

	c, err := client.New()
	if err != nil {
		return err
	}
	notifs, err := c.GetNotifications(after, limit)
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(notifs)
	}
	if len(notifs) == 0 {
		fmt.Println("No notifications.")
		return nil
	}
	typeNames := map[int]string{
		0: "expense_added", 1: "expense_updated", 2: "expense_deleted",
		3: "comment_added", 4: "added_to_group", 5: "removed_from_group",
		6: "group_deleted", 7: "group_settings", 8: "added_as_friend",
		9: "removed_as_friend", 10: "news", 11: "debt_simplification",
		12: "group_undeleted", 13: "expense_undeleted",
		14: "group_currency_conv", 15: "friend_currency_conv",
	}
	for _, n := range notifs {
		tName := typeNames[n.Type]
		if tName == "" {
			tName = fmt.Sprintf("type_%d", n.Type)
		}
		date := ""
		if len(n.CreatedAt) >= 10 {
			date = n.CreatedAt[:10]
		}
		content := stripHTML(n.Content)
		if len(content) > 80 {
			content = content[:77] + "..."
		}
		fmt.Printf("[%s] %-22s %s\n", date, tName, content)
	}
	return nil
}

func cmdCurrencies() error {
	c, err := client.New()
	if err != nil {
		return err
	}
	currencies, err := c.GetCurrencies()
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(currencies)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "CODE\tUNIT\n")
	for _, cur := range currencies {
		fmt.Fprintf(w, "%s\t%s\n", cur.CurrencyCode, cur.Unit)
	}
	w.Flush()
	return nil
}

func cmdCategories() error {
	c, err := client.New()
	if err != nil {
		return err
	}
	categories, err := c.GetCategories()
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(categories)
	}
	for _, cat := range categories {
		fmt.Printf("📂 %s (ID: %d)\n", cat.Name, cat.ID)
		for _, sub := range cat.Subcategories {
			fmt.Printf("   └─ %s (ID: %d)\n", sub.Name, sub.ID)
		}
	}
	return nil
}

func cmdBalances(args []string) error {
	groupID, _ := flagVal(args, "--group", "-g")

	c, err := client.New()
	if err != nil {
		return err
	}

	me, err := c.GetCurrentUser()
	if err != nil {
		return err
	}

	if groupID != "" {
		// Show balances for a specific group
		g, err := c.GetGroup(mustAtoi(groupID))
		if err != nil {
			return err
		}
		if jsonOutput {
			return outputJSON(g.SimplifiedDebts)
		}
		idName := make(map[int]string)
		for _, m := range g.Members {
			idName[m.ID] = m.DisplayName()
		}
		fmt.Printf("📁 %s — Balances\n\n", g.Name)
		debts := g.SimplifiedDebts
		if len(debts) == 0 {
			debts = g.OriginalDebts
		}
		if len(debts) == 0 {
			fmt.Println("  All settled up! 🎉")
			return nil
		}
		for _, d := range debts {
			fromName := idName[d.From]
			toName := idName[d.To]
			arrow := "→"
			if d.From == me.ID {
				arrow = "→ (you owe)"
			} else if d.To == me.ID {
				arrow = "→ (owes you)"
			}
			fmt.Printf("  %s %s %s: %s %s\n", fromName, arrow, toName, d.Amount, d.CurrencyCode)
		}
		return nil
	}

	// Show overall balances across all friends
	friends, err := c.GetFriends()
	if err != nil {
		return err
	}
	if jsonOutput {
		return outputJSON(friends)
	}
	fmt.Println("💰 Your balances:")
	anyBalance := false
	owedToYou := map[string]float64{}
	youOwe := map[string]float64{}

	for _, f := range friends {
		for _, b := range f.Balance {
			amt, _ := strconv.ParseFloat(b.Amount, 64)
			if amt == 0 {
				continue
			}
			anyBalance = true
			if amt > 0 {
				fmt.Printf("  ✅ %s owes you %s %s\n", f.DisplayName(), b.Amount, b.CurrencyCode)
				owedToYou[b.CurrencyCode] += amt
			} else {
				fmt.Printf("  🔴 You owe %s %s %s\n", f.DisplayName(), b.Amount[1:], b.CurrencyCode)
				youOwe[b.CurrencyCode] += -amt
			}
		}
	}
	if !anyBalance {
		fmt.Println("  All settled up! 🎉")
		return nil
	}
	fmt.Println()
	fmt.Println("  Summary:")
	for cur, amt := range owedToYou {
		fmt.Printf("    Owed to you: %.2f %s\n", amt, cur)
	}
	for cur, amt := range youOwe {
		fmt.Printf("    You owe:     %.2f %s\n", amt, cur)
	}
	return nil
}

// Strip HTML tags for display
func stripHTML(s string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	return re.ReplaceAllString(s, "")
}
