package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const baseURL = "https://secure.splitwise.com/api/v3.0"

type Client struct {
	token      string
	httpClient *http.Client
}

func New() (*Client, error) {
	token := os.Getenv("SPLITWISE_API_KEY")
	if token == "" {
		// Try reading from config file
		home, _ := os.UserHomeDir()
		data, err := os.ReadFile(filepath.Join(home, ".splitwise-cli"))
		if err == nil {
			token = strings.TrimSpace(string(data))
		}
	}
	if token == "" {
		return nil, fmt.Errorf("no API key found. Set SPLITWISE_API_KEY env var or run: splitwise-cli auth <key>")
	}
	return &Client{token: token, httpClient: &http.Client{}}, nil
}

func (c *Client) get(path string, params map[string]string) ([]byte, error) {
	u := baseURL + path
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			if v != "" {
				q.Set(k, v)
			}
		}
		if encoded := q.Encode(); encoded != "" {
			u += "?" + encoded
		}
	}
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func (c *Client) post(path string, payload interface{}) ([]byte, error) {
	u := baseURL + path
	var reqBody io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(data)
	}
	req, err := http.NewRequest("POST", u, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

// ---------- Users ----------

type User struct {
	ID                 int                     `json:"id"`
	FirstName          string                  `json:"first_name"`
	LastName           *string                 `json:"last_name"`
	Email              string                  `json:"email"`
	RegistrationStatus string                  `json:"registration_status"`
	Picture            *Picture                `json:"picture,omitempty"`
	CustomPicture      bool                    `json:"custom_picture"`
	NotificationsRead  string                  `json:"notifications_read,omitempty"`
	NotificationsCount int                     `json:"notifications_count,omitempty"`
	DefaultCurrency    string                  `json:"default_currency,omitempty"`
	Locale             string                  `json:"locale,omitempty"`
	CountryCode        string                  `json:"country_code,omitempty"`
	DateFormat         string                  `json:"date_format,omitempty"`
	Notifications      *NotificationSettings   `json:"notifications,omitempty"`
}

type Picture struct {
	Small  string `json:"small"`
	Medium string `json:"medium"`
	Large  string `json:"large"`
}

type NotificationSettings struct {
	AddedAsFriend  bool `json:"added_as_friend"`
	AddedToGroup   bool `json:"added_to_group"`
	ExpenseAdded   bool `json:"expense_added"`
	ExpenseUpdated bool `json:"expense_updated"`
	Bills          bool `json:"bills"`
	Payments       bool `json:"payments"`
	MonthlySummary bool `json:"monthly_summary"`
	Announcements  bool `json:"announcements"`
}

func (u User) DisplayName() string {
	if u.LastName != nil && *u.LastName != "" {
		return u.FirstName + " " + *u.LastName
	}
	return u.FirstName
}

func (c *Client) GetCurrentUser() (*User, error) {
	data, err := c.get("/get_current_user", nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ User User `json:"user"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.User, nil
}

func (c *Client) GetUser(id int) (*User, error) {
	data, err := c.get(fmt.Sprintf("/get_user/%d", id), nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ User User `json:"user"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.User, nil
}

func (c *Client) UpdateUser(id int, fields map[string]string) (*User, error) {
	data, err := c.post(fmt.Sprintf("/update_user/%d", id), fields)
	if err != nil {
		return nil, err
	}
	var resp User
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ---------- Groups ----------

type Balance struct {
	CurrencyCode string `json:"currency_code"`
	Amount       string `json:"amount"`
}

type Debt struct {
	From         int    `json:"from"`
	To           int    `json:"to"`
	Amount       string `json:"amount"`
	CurrencyCode string `json:"currency_code"`
}

type GroupMember struct {
	ID                 int       `json:"id"`
	FirstName          string    `json:"first_name"`
	LastName           *string   `json:"last_name"`
	Email              string    `json:"email"`
	RegistrationStatus string    `json:"registration_status"`
	Balance            []Balance `json:"balance"`
}

func (m GroupMember) DisplayName() string {
	if m.LastName != nil && *m.LastName != "" {
		return m.FirstName + " " + *m.LastName
	}
	return m.FirstName
}

type Group struct {
	ID                int           `json:"id"`
	Name              string        `json:"name"`
	GroupType         *string       `json:"group_type"`
	CreatedAt         string        `json:"created_at,omitempty"`
	UpdatedAt         string        `json:"updated_at"`
	SimplifyByDefault bool          `json:"simplify_by_default"`
	Members           []GroupMember `json:"members"`
	OriginalDebts     []Debt        `json:"original_debts"`
	SimplifiedDebts   []Debt        `json:"simplified_debts"`
	InviteLink        string        `json:"invite_link,omitempty"`
}

func (c *Client) GetGroups() ([]Group, error) {
	data, err := c.get("/get_groups", nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ Groups []Group `json:"groups"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return resp.Groups, nil
}

func (c *Client) GetGroup(id int) (*Group, error) {
	data, err := c.get(fmt.Sprintf("/get_group/%d", id), nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ Group Group `json:"group"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.Group, nil
}

func (c *Client) CreateGroup(payload map[string]interface{}) (*Group, error) {
	data, err := c.post("/create_group", payload)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Group  Group `json:"group"`
		Errors json.RawMessage `json:"errors,omitempty"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.Group, nil
}

func (c *Client) DeleteGroup(id int) error {
	data, err := c.post(fmt.Sprintf("/delete_group/%d", id), nil)
	if err != nil {
		return err
	}
	var resp struct {
		Success bool `json:"success"`
	}
	json.Unmarshal(data, &resp)
	if !resp.Success {
		return fmt.Errorf("failed to delete group: %s", string(data))
	}
	return nil
}

func (c *Client) UndeleteGroup(id int) error {
	data, err := c.post(fmt.Sprintf("/undelete_group/%d", id), nil)
	if err != nil {
		return err
	}
	var resp struct {
		Success bool     `json:"success"`
		Errors  []string `json:"errors"`
	}
	json.Unmarshal(data, &resp)
	if !resp.Success {
		return fmt.Errorf("failed to restore group: %v", resp.Errors)
	}
	return nil
}

func (c *Client) AddUserToGroup(payload map[string]interface{}) error {
	data, err := c.post("/add_user_to_group", payload)
	if err != nil {
		return err
	}
	var resp struct {
		Success bool `json:"success"`
	}
	json.Unmarshal(data, &resp)
	if !resp.Success {
		return fmt.Errorf("failed: %s", string(data))
	}
	return nil
}

func (c *Client) RemoveUserFromGroup(groupID, userID int) error {
	payload := map[string]interface{}{
		"group_id": groupID,
		"user_id":  userID,
	}
	data, err := c.post("/remove_user_from_group", payload)
	if err != nil {
		return err
	}
	var resp struct {
		Success bool `json:"success"`
	}
	json.Unmarshal(data, &resp)
	if !resp.Success {
		return fmt.Errorf("failed: %s", string(data))
	}
	return nil
}

// ---------- Friends ----------

type Friend struct {
	ID                 int       `json:"id"`
	FirstName          string    `json:"first_name"`
	LastName           *string   `json:"last_name"`
	Email              string    `json:"email"`
	RegistrationStatus string    `json:"registration_status"`
	Picture            *Picture  `json:"picture,omitempty"`
	Balance            []Balance `json:"balance"`
	Groups             []struct {
		GroupID int       `json:"group_id"`
		Balance []Balance `json:"balance"`
	} `json:"groups"`
	UpdatedAt string `json:"updated_at"`
}

func (f Friend) DisplayName() string {
	if f.LastName != nil && *f.LastName != "" {
		return f.FirstName + " " + *f.LastName
	}
	return f.FirstName
}

func (c *Client) GetFriends() ([]Friend, error) {
	data, err := c.get("/get_friends", nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ Friends []Friend `json:"friends"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return resp.Friends, nil
}

func (c *Client) GetFriend(id int) (*Friend, error) {
	data, err := c.get(fmt.Sprintf("/get_friend/%d", id), nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ Friend Friend `json:"friend"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.Friend, nil
}

func (c *Client) CreateFriend(email, firstName, lastName string) (*Friend, error) {
	payload := map[string]string{
		"user_email":      email,
		"user_first_name": firstName,
		"user_last_name":  lastName,
	}
	data, err := c.post("/create_friend", payload)
	if err != nil {
		return nil, err
	}
	var resp struct{ Friend Friend `json:"friend"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.Friend, nil
}

func (c *Client) DeleteFriend(id int) error {
	data, err := c.post(fmt.Sprintf("/delete_friend/%d", id), nil)
	if err != nil {
		return err
	}
	var resp struct {
		Success bool `json:"success"`
	}
	json.Unmarshal(data, &resp)
	if !resp.Success {
		return fmt.Errorf("failed: %s", string(data))
	}
	return nil
}

// ---------- Expenses ----------

type Share struct {
	UserID    int    `json:"user_id"`
	PaidShare string `json:"paid_share"`
	OwedShare string `json:"owed_share"`
	NetBalance string `json:"net_balance"`
	User      *User  `json:"user,omitempty"`
}

type Repayment struct {
	From   int    `json:"from"`
	To     int    `json:"to"`
	Amount string `json:"amount"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Expense struct {
	ID                   int64       `json:"id"`
	GroupID              *int        `json:"group_id"`
	FriendshipID         *int        `json:"friendship_id"`
	ExpenseBundleID      *int        `json:"expense_bundle_id"`
	Description          string      `json:"description"`
	Repeats              bool        `json:"repeats"`
	RepeatInterval       string      `json:"repeat_interval"`
	EmailReminder        bool        `json:"email_reminder"`
	EmailReminderInAdv   *int        `json:"email_reminder_in_advance"`
	NextRepeat           *string     `json:"next_repeat"`
	Details              *string     `json:"details"`
	CommentsCount        int         `json:"comments_count"`
	Payment              bool        `json:"payment"`
	TransactionConfirmed bool        `json:"transaction_confirmed"`
	Cost                 string      `json:"cost"`
	CurrencyCode         string      `json:"currency_code"`
	Repayments           []Repayment `json:"repayments"`
	Date                 string      `json:"date"`
	CreatedAt            string      `json:"created_at"`
	CreatedBy            *User       `json:"created_by"`
	UpdatedAt            string      `json:"updated_at"`
	UpdatedBy            *User       `json:"updated_by"`
	DeletedAt            *string     `json:"deleted_at"`
	DeletedBy            *User       `json:"deleted_by"`
	Category             *Category   `json:"category"`
	Users                []Share     `json:"users"`
	Comments             []Comment   `json:"comments"`
}

type GetExpensesParams struct {
	GroupID       string
	FriendID      string
	DatedAfter    string
	DatedBefore   string
	UpdatedAfter  string
	UpdatedBefore string
	Limit         string
	Offset        string
}

func (c *Client) GetExpenses(p GetExpensesParams) ([]Expense, error) {
	params := map[string]string{
		"group_id":       p.GroupID,
		"friend_id":      p.FriendID,
		"dated_after":    p.DatedAfter,
		"dated_before":   p.DatedBefore,
		"updated_after":  p.UpdatedAfter,
		"updated_before": p.UpdatedBefore,
		"limit":          p.Limit,
		"offset":         p.Offset,
	}
	data, err := c.get("/get_expenses", params)
	if err != nil {
		return nil, err
	}
	var resp struct{ Expenses []Expense `json:"expenses"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return resp.Expenses, nil
}

func (c *Client) GetExpense(id int) (*Expense, error) {
	data, err := c.get(fmt.Sprintf("/get_expense/%d", id), nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ Expense Expense `json:"expense"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.Expense, nil
}

func (c *Client) CreateExpense(payload map[string]interface{}) ([]Expense, error) {
	data, err := c.post("/create_expense", payload)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Expenses []Expense       `json:"expenses"`
		Errors   json.RawMessage `json:"errors"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	// Check if errors is non-empty
	errStr := string(resp.Errors)
	if errStr != "" && errStr != "{}" && errStr != "null" {
		return nil, fmt.Errorf("API errors: %s", errStr)
	}
	return resp.Expenses, nil
}

func (c *Client) UpdateExpense(id int, payload map[string]interface{}) ([]Expense, error) {
	data, err := c.post(fmt.Sprintf("/update_expense/%d", id), payload)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Expenses []Expense       `json:"expenses"`
		Errors   json.RawMessage `json:"errors"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	errStr := string(resp.Errors)
	if errStr != "" && errStr != "{}" && errStr != "null" {
		return nil, fmt.Errorf("API errors: %s", errStr)
	}
	return resp.Expenses, nil
}

func (c *Client) DeleteExpense(id int) error {
	data, err := c.post(fmt.Sprintf("/delete_expense/%d", id), nil)
	if err != nil {
		return err
	}
	var resp struct {
		Success bool `json:"success"`
	}
	json.Unmarshal(data, &resp)
	if !resp.Success {
		return fmt.Errorf("failed: %s", string(data))
	}
	return nil
}

func (c *Client) UndeleteExpense(id int) error {
	data, err := c.post(fmt.Sprintf("/undelete_expense/%d", id), nil)
	if err != nil {
		return err
	}
	var resp struct {
		Success bool `json:"success"`
	}
	json.Unmarshal(data, &resp)
	if !resp.Success {
		return fmt.Errorf("failed: %s", string(data))
	}
	return nil
}

// ---------- Comments ----------

type Comment struct {
	ID           int     `json:"id"`
	Content      string  `json:"content"`
	CommentType  string  `json:"comment_type"`
	RelationType string  `json:"relation_type"`
	RelationID   int     `json:"relation_id"`
	CreatedAt    string  `json:"created_at"`
	DeletedAt    *string `json:"deleted_at"`
	User         *User   `json:"user,omitempty"`
}

func (c *Client) GetComments(expenseID int) ([]Comment, error) {
	data, err := c.get("/get_comments", map[string]string{
		"expense_id": fmt.Sprintf("%d", expenseID),
	})
	if err != nil {
		return nil, err
	}
	var resp struct{ Comments []Comment `json:"comments"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return resp.Comments, nil
}

func (c *Client) CreateComment(expenseID int, content string) (*Comment, error) {
	payload := map[string]interface{}{
		"expense_id": expenseID,
		"content":    content,
	}
	data, err := c.post("/create_comment", payload)
	if err != nil {
		return nil, err
	}
	var resp struct{ Comment Comment `json:"comment"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.Comment, nil
}

func (c *Client) DeleteComment(id int) (*Comment, error) {
	data, err := c.post(fmt.Sprintf("/delete_comment/%d", id), nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ Comment Comment `json:"comment"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp.Comment, nil
}

// ---------- Notifications ----------

type Notification struct {
	ID        int    `json:"id"`
	Type      int    `json:"type"`
	CreatedAt string `json:"created_at"`
	CreatedBy int    `json:"created_by"`
	Source    *struct {
		Type string `json:"type"`
		ID   int    `json:"id"`
		URL  *string `json:"url"`
	} `json:"source"`
	ImageURL   string `json:"image_url"`
	ImageShape string `json:"image_shape"`
	Content    string `json:"content"`
}

func (c *Client) GetNotifications(updatedAfter string, limit string) ([]Notification, error) {
	params := map[string]string{
		"updated_after": updatedAfter,
		"limit":         limit,
	}
	data, err := c.get("/get_notifications", params)
	if err != nil {
		return nil, err
	}
	var resp struct{ Notifications []Notification `json:"notifications"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return resp.Notifications, nil
}

// ---------- Other ----------

type Currency struct {
	CurrencyCode string `json:"currency_code"`
	Unit         string `json:"unit"`
}

func (c *Client) GetCurrencies() ([]Currency, error) {
	data, err := c.get("/get_currencies", nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ Currencies []Currency `json:"currencies"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return resp.Currencies, nil
}

type ParentCategory struct {
	ID            int        `json:"id"`
	Name          string     `json:"name"`
	Icon          string     `json:"icon"`
	Subcategories []Category `json:"subcategories"`
}

type Category2 struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

func (c *Client) GetCategories() ([]ParentCategory, error) {
	data, err := c.get("/get_categories", nil)
	if err != nil {
		return nil, err
	}
	var resp struct{ Categories []ParentCategory `json:"categories"` }
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return resp.Categories, nil
}
