package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type CLIRequest struct {
	Query     string `json:"query"`
	ApiKey    string `json:"apikey"`
	KeyStore  string `json:"key"`
	Values    []any  `json:"values"`
	Database  string `json:"db"`
	TTL       int64  `json:"ttl"`
	MasterKey string `json:"encrypt"`
}

type CLIResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Result  []any  `json:"result"`
}

type CLIResponseLike struct {
	Status  string           `json:"status"`
	Message string           `json:"message"`
	Result  map[string][]any `json:"result"`
}

type CLIConfig struct {
	ServerURL string `json:"server_url"`
	ApiKey    string `json:"apikey"`
	Database  string `json:"default_database"`
	MasterKey string `json:"master_key"`
}

var config CLIConfig

func main() {
	// Cargar configuración
	loadConfig()

	fmt.Println("🔸 RestBadger CLI v1.0")
	fmt.Println("🔸 Type 'help' for commands or 'exit' to quit")
	fmt.Printf("🔸 Connected to: %s\n", config.ServerURL)
	fmt.Printf("🔸 Default database: %s\n\n", config.Database)

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("restbadger> ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			fmt.Println("👋 Goodbye!")
			break
		}

		processCommand(input)
	}
}

func loadConfig() {
	// Intentar cargar configuración existente
	if data, err := os.ReadFile("cli-config.json"); err == nil {
		json.Unmarshal(data, &config)
	} else {
		// Configuración por defecto
		config = CLIConfig{
			ServerURL: "http://localhost:3308",
			ApiKey:    "gorms",
			Database:  "default",
			MasterKey: "RestBadger-Test-Key-32-bytes-lon",
		}
		saveConfig()
	}
}

func saveConfig() {
	data, _ := json.MarshalIndent(config, "", "  ")
	os.WriteFile("cli-config.json", data, 0644)
}

func processCommand(input string) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return
	}

	command := strings.ToUpper(parts[0])

	switch command {
	case "HELP":
		showHelp()
	case "CONFIG":
		handleConfig(parts[1:])
	case "USE":
		handleUse(parts[1:])
	case "ENCRYPT":
		handleEncrypt(parts[1:])
	case "INSERT":
		handleInsert(parts[1:])
	case "SELECT":
		handleSelect(parts[1:])
	case "UPDATE":
		handleUpdate(parts[1:])
	case "DELETE":
		handleDelete(parts[1:])
	case "LIKE":
		handleLike(parts[1:])
	case "BACKUP":
		handleBackup()
	case "RESTORE":
		handleRestore(parts[1:])
	case "COMPRESS":
		handleCompress()
	case "STATS":
		handleStats()
	case "LIST":
		handleList()
	default:
		fmt.Printf("❌ Unknown command: %s. Type 'help' for available commands.\n", command)
	}
}

func showHelp() {
	fmt.Println(`
📋 Available Commands:

🔧 Configuration:
  config show                    - Show current configuration
  config server <url>           - Set server URL (default: http://localhost:3308)
  config apikey <key>           - Set API key (default: gorms)
  use <database>                - Switch to database
  encrypt <32-byte-key>         - Set encryption key for current session
  encrypt off                   - Disable encryption

📊 Data Operations:
  insert <key> <value1> [value2] ...     - Insert data
  insert <key> <value1> ttl:<seconds>    - Insert with TTL
  select <key>                           - Get data by key
  update <key> <value1> [value2] ...     - Update existing data
  delete <key>                           - Delete data
  like <prefix> [limit]                  - Search by prefix (default limit: 10)

🗄️ Database Operations:
  backup                        - Create database backup
  restore <backup_file>         - Restore from backup
  compress                      - Run garbage collection
  stats                         - Show database statistics
  list                          - List all databases

🔹 Examples:
  insert user_123 "John" "Doe" 25
  insert session_abc "token" ttl:3600
  select user_123
  like user_ 5
  use products
  encrypt "my-32-byte-encryption-key-here12"
`)
}

func handleConfig(args []string) {
	if len(args) == 0 || args[0] == "show" {
		fmt.Printf("📋 Current Configuration:\n")
		fmt.Printf("  Server URL: %s\n", config.ServerURL)
		fmt.Printf("  API Key: %s\n", config.ApiKey)
		fmt.Printf("  Database: %s\n", config.Database)
		fmt.Printf("  Encryption: %s\n", map[bool]string{true: "ON", false: "OFF"}[config.MasterKey != ""])
		return
	}

	switch args[0] {
	case "server":
		if len(args) > 1 {
			config.ServerURL = args[1]
			saveConfig()
			fmt.Printf("✅ Server URL updated to: %s\n", config.ServerURL)
		}
	case "apikey":
		if len(args) > 1 {
			config.ApiKey = args[1]
			saveConfig()
			fmt.Printf("✅ API Key updated\n")
		}
	default:
		fmt.Printf("❌ Unknown config option: %s\n", args[0])
	}
}

func handleUse(args []string) {
	if len(args) == 0 {
		fmt.Println("❌ Usage: use <database_name>")
		return
	}

	config.Database = args[0]
	saveConfig()
	fmt.Printf("✅ Switched to database: %s\n", config.Database)
}

func handleEncrypt(args []string) {
	if len(args) == 0 {
		fmt.Println("❌ Usage: encrypt <32-byte-key> or encrypt off")
		return
	}
	key := strings.Join(args, " ")
	hhh := []byte(key)
	if len(hhh) != 32 {
		fmt.Printf("❌ Encryption key must be exactly 32 bytes (got %d)\n", len(hhh))
		return
	}

	config.MasterKey = key
	fmt.Println("🔒 Encryption enabled")
}

func handleInsert(args []string) {
	if len(args) < 2 {
		fmt.Println("❌ Usage: insert <key> <value1> [value2] ... [ttl:<seconds>]")
		return
	}

	key := args[0]
	values := []any{}
	ttl := int64(0)

	for i, arg := range args[1:] {
		if strings.HasPrefix(arg, "ttl:") {
			ttlStr := strings.TrimPrefix(arg, "ttl:")
			if t, err := strconv.ParseInt(ttlStr, 10, 64); err == nil {
				ttl = t
			}
			// Remove TTL from values
			args = append(args[:i+1], args[i+2:]...)
			break
		}
	}

	for _, arg := range args[1:] {
		if !strings.HasPrefix(arg, "ttl:") {
			values = append(values, arg)
		}
	}

	req := CLIRequest{
		Query:     "INSERT",
		ApiKey:    config.ApiKey,
		KeyStore:  key,
		Values:    values,
		Database:  config.Database,
		TTL:       ttl,
		MasterKey: config.MasterKey,
	}

	response := sendRequest(req)
	if response != nil {
		if response.Status == "success" {
			fmt.Printf("✅ Inserted: %s\n", key)
			if ttl > 0 {
				fmt.Printf("⏰ TTL: %d seconds\n", ttl)
			}
		} else {
			fmt.Printf("❌ Error: %s\n", response.Message)
		}
	}
}

func handleSelect(args []string) {
	if len(args) == 0 {
		fmt.Println("❌ Usage: select <key>")
		return
	}

	req := CLIRequest{
		Query:     "SELECT",
		ApiKey:    config.ApiKey,
		KeyStore:  args[0],
		Database:  config.Database,
		MasterKey: config.MasterKey,
	}

	response := sendRequest(req)
	if response != nil {
		if response.Status == "success" {
			fmt.Printf("📄 Key: %s\n", args[0])
			jsonData, _ := json.MarshalIndent(response.Result, "", "    ")
			fmt.Printf("📊 Data: %v\n", string(jsonData))
		} else {
			fmt.Printf("❌ Error: %s\n", response.Message)
		}
	}
}

func handleUpdate(args []string) {
	if len(args) < 2 {
		fmt.Println("❌ Usage: update <key> <value1> [value2] ...")
		return
	}

	key := args[0]
	values := []any{}
	for _, arg := range args[1:] {
		values = append(values, arg)
	}

	req := CLIRequest{
		Query:     "UPDATE",
		ApiKey:    config.ApiKey,
		KeyStore:  key,
		Values:    values,
		Database:  config.Database,
		MasterKey: config.MasterKey,
	}

	response := sendRequest(req)
	if response != nil {
		if response.Status == "success" {
			fmt.Printf("✅ Updated: %s\n", key)
		} else {
			fmt.Printf("❌ Error: %s\n", response.Message)
		}
	}
}

func handleDelete(args []string) {
	if len(args) == 0 {
		fmt.Println("❌ Usage: delete <key>")
		return
	}

	req := CLIRequest{
		Query:     "DELETE",
		ApiKey:    config.ApiKey,
		KeyStore:  args[0],
		Database:  config.Database,
		MasterKey: config.MasterKey,
	}

	response := sendRequest(req)
	if response != nil {
		if response.Status == "success" {
			fmt.Printf("✅ Deleted: %s\n", args[0])
		} else {
			fmt.Printf("❌ Error: %s\n", response.Message)
		}
	}
}

func handleLike(args []string) {
	if len(args) == 0 {
		fmt.Println("❌ Usage: like <prefix> [limit]")
		return
	}

	prefix := args[0]
	limit := 10.0 // Default limit

	if len(args) > 1 {
		if l, err := strconv.ParseFloat(args[1], 64); err == nil {
			limit = l
		}
	}

	req := CLIRequest{
		Query:     "LIKE",
		ApiKey:    config.ApiKey,
		KeyStore:  prefix,
		Values:    []any{limit},
		Database:  config.Database,
		MasterKey: config.MasterKey,
	}

	response := sendRequestLike(req)
	if response != nil {
		if response.Status == "success" {
			fmt.Printf("🔍 Search results for prefix '%s':\n", prefix)
			if len(response.Result) > 0 { // ← Verificar si hay resultados
				for key, value := range response.Result { // ← Usar key en lugar de k
					jsonData, _ := json.MarshalIndent(value, "", "    ")
					fmt.Printf("  📄 %s: %v\n", key, string(jsonData)) // ← Mostrar key y value
				}
				fmt.Printf("  📊 Found %d result(s)\n", len(response.Result))
			} else {
				fmt.Println("  📭 No results found")
			}
		} else {
			fmt.Printf("❌ Error: %s\n", response.Message)
		}
	}
}

func handleBackup() {
	req := CLIRequest{
		Query:     "BACKUP",
		ApiKey:    config.ApiKey,
		Database:  config.Database,
		MasterKey: config.MasterKey,
	}

	response := sendRequest(req)
	if response != nil {
		if response.Status == "success" {
			fmt.Printf("✅ Backup created for database: %s\n", config.Database)
		} else {
			fmt.Printf("❌ Error: %s\n", response.Message)
		}
	}
}

func handleRestore(args []string) {
	if len(args) == 0 {
		fmt.Println("❌ Usage: restore <backup_file>")
		return
	}

	req := CLIRequest{
		Query:     "RESTORE",
		ApiKey:    config.ApiKey,
		KeyStore:  args[0],
		Database:  config.Database,
		MasterKey: config.MasterKey,
	}

	response := sendRequest(req)
	if response != nil {
		if response.Status == "success" {
			fmt.Printf("✅ Database restored from: %s\n", args[0])
		} else {
			fmt.Printf("❌ Error: %s\n", response.Message)
		}
	}
}

func handleCompress() {
	req := CLIRequest{
		Query:     "COMPRESS",
		ApiKey:    config.ApiKey,
		Database:  config.Database,
		MasterKey: config.MasterKey,
	}

	response := sendRequest(req)
	if response != nil {
		if response.Status == "success" {
			fmt.Printf("✅ Database compressed: %s\n", config.Database)
		} else {
			fmt.Printf("❌ Error: %s\n", response.Message)
		}
	}
}

func handleStats() {
	fmt.Printf("📊 Database statistics for: %s\n", config.Database)
	fmt.Println("(This would show database size, number of keys, etc.)")
	// Implementar cuando tengas endpoint de stats
}

func handleList() {
	fmt.Println("📋 Available databases:")
	fmt.Println("(This would list all databases)")
	// Implementar cuando tengas endpoint para listar DBs
}

func sendRequest(req CLIRequest) *CLIResponse {
	jsonData, err := json.Marshal(req)
	if err != nil {
		fmt.Printf("❌ Error creating request: %v\n", err)
		return nil
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(config.ServerURL+"/data", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ Error connecting to server: %v\n", err)
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Error reading response: %v\n", err)
		return nil
	}

	var response CLIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("❌ Error parsing response: %v\n", err)
		return nil
	}

	return &response
}

func sendRequestLike(req CLIRequest) *CLIResponseLike {
	jsonData, err := json.Marshal(req)
	if err != nil {
		fmt.Printf("❌ Error creating request: %v\n", err)
		return nil
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(config.ServerURL+"/data", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ Error connecting to server: %v\n", err)
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Error reading response: %v\n", err)
		return nil
	}

	var response CLIResponseLike
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("❌ Error parsing response: %v\n", err)
		return nil
	}

	return &response
}
