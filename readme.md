# RestBadger CLI

A command-line interface for interacting with RestBadger database server. This CLI provides an interactive shell with full support for all RestBadger operations including multi-database management, encryption, and TTL functionality.

## Features

- 🖥️ **Interactive Shell** - User-friendly command prompt
- 🔧 **Configuration Management** - Persistent settings with auto-save
- 🗄️ **Multi-Database Support** - Switch between databases seamlessly  
- 🔒 **Encryption Support** - AES-256 encryption with 32-byte keys
- ⏰ **TTL Operations** - Insert data with automatic expiration
- 🔍 **Advanced Search** - Prefix-based queries with pagination
- 📋 **JSON Formatting** - Pretty-printed data output
- 🛡️ **Error Handling** - Clear error messages and validation
- 💾 **Backup & Restore** - Database backup operations
- 📊 **Data Operations** - Full CRUD functionality

## Installation

### Prerequisites
- Go 1.18 or higher
- RestBadger server running

### Build from Source
```bash
git clone <repository-url>
cd restbadger-cli
go build -o restbadger-cli cli.go
```

### Run
```bash
./restbadger-cli
```

## Quick Start

### First Launch
On first run, the CLI creates a default configuration:

```bash
🔸 RestBadger CLI v1.0
🔸 Type 'help' for commands or 'exit' to quit
🔸 Connected to: http://localhost:3308
🔸 Default database: default

restbadger> 
```

### Basic Commands
```bash
# View help
restbadger> help

# Insert data
restbadger> insert user_123 "John" "Doe" 25

# Query data  
restbadger> select user_123

# Search by prefix
restbadger> like user_ 10

# Exit
restbadger> exit
```

## Configuration

### Automatic Configuration
The CLI automatically creates `cli-config.json` with default settings:

```json
{
  "server_url": "http://localhost:3308",
  "apikey": "gorms", 
  "default_database": "default",
  "master_key": "RestBadger-Test-Key-32-bytes-lon"
}
```

### Configuration Commands

```bash
# Show current configuration
restbadger> config show

# Change server URL
restbadger> config server http://localhost:3308

# Change API key
restbadger> config apikey your_api_key
```

## Database Operations

### Switch Database
```bash
# Switch to a different database
restbadger> use products
✅ Switched to database: products

# All subsequent operations use 'products' database
restbadger> insert product_123 "Laptop" 999.99 "Electronics"
```

### Encryption
```bash
# Enable encryption (32-byte key required)
restbadger> encrypt "my-super-secret-32-byte-key-here"
🔒 Encryption enabled

# Disable encryption
restbadger> encrypt off
🔓 Encryption disabled
```

## Data Operations

### Insert Data
```bash
# Basic insert
restbadger> insert user_123 "John" "Doe" 25
✅ Inserted: user_123

# Insert with TTL (expires in 3600 seconds)
restbadger> insert session_abc "token123" "active" ttl:3600
✅ Inserted: session_abc
⏰ TTL: 3600 seconds

# Insert multiple values
restbadger> insert product_456 "Smartphone" 699.99 "Electronics" "In Stock"
```

### Query Data
```bash
# Select by key
restbadger> select user_123
📄 Key: user_123
📊 Data: [
    "John",
    "Doe", 
    25
]
```

### Update Data
```bash
# Update existing record
restbadger> update user_123 "John" "Smith" 26
✅ Updated: user_123
```

### Delete Data
```bash
# Delete by key
restbadger> delete user_123
✅ Deleted: user_123
```

### Search Operations
```bash
# Search by prefix (default limit: 10)
restbadger> like user_
🔍 Search results for prefix 'user_':
  📄 user_123: [
    "John",
    "Doe",
    25
]
  📄 user_456: [
    "Jane", 
    "Smith",
    30
]
  📊 Found 2 result(s)

# Search with custom limit
restbadger> like product_ 5
```

## Database Management

### Backup
```bash
# Create backup of current database
restbadger> backup
✅ Backup created for database: users
```

### Restore
```bash
# Restore from backup file
restbadger> restore backups/users_2024-12-01_10_30_00.bak
✅ Database restored from: backups/users_2024-12-01_10_30_00.bak
```

### Compression
```bash
# Run garbage collection
restbadger> compress
✅ Database compressed: users
```

## Advanced Usage

### Working with Multiple Databases
```bash
# Users database
restbadger> use users
restbadger> insert user_123 "John" "Doe" 25

# Switch to products database  
restbadger> use products
restbadger> insert product_456 "Laptop" 999.99

# Switch to sessions database with TTL
restbadger> use sessions
restbadger> insert session_abc "token123" ttl:1800
```

### Encrypted Database Operations
```bash
# Set encryption key
restbadger> encrypt "my-32-byte-encryption-key-here12"
🔒 Encryption enabled

# Switch to secure database
restbadger> use vault

# All operations now use encryption
restbadger> insert secret_123 "confidential" "data"
restbadger> select secret_123
```

### Session Examples
```bash
# E-commerce session
restbadger> use ecommerce
restbadger> insert user_john "John Doe" "john@email.com" "premium"
restbadger> insert product_laptop "Gaming Laptop" 1299.99 "Electronics"
restbadger> like user_ 5

# Temporary data with TTL
restbadger> use cache  
restbadger> insert api_response_123 "cached_data" ttl:300
restbadger> insert otp_456789 "verification_code" ttl:600
```

## Command Reference

### Configuration Commands
| Command | Description | Example |
|---------|-------------|---------|
| `config show` | Display current configuration | `config show` |
| `config server <url>` | Set server URL | `config server http://localhost:3308` |
| `config apikey <key>` | Set API key | `config apikey myapikey` |
| `use <database>` | Switch database | `use products` |
| `encrypt <key>` | Set encryption key | `encrypt "32-byte-key-here"` |
| `encrypt off` | Disable encryption | `encrypt off` |

### Data Commands
| Command | Description | Example |
|---------|-------------|---------|
| `insert <key> <values...>` | Insert data | `insert user_123 "John" "Doe" 25` |
| `insert <key> <values...> ttl:<sec>` | Insert with TTL | `insert session_abc "token" ttl:3600` |
| `select <key>` | Get data by key | `select user_123` |
| `update <key> <values...>` | Update existing data | `update user_123 "John" "Smith" 26` |
| `delete <key>` | Delete data | `delete user_123` |
| `like <prefix> [limit]` | Search by prefix | `like user_ 10` |

### Database Commands
| Command | Description | Example |
|---------|-------------|---------|
| `backup` | Create database backup | `backup` |
| `restore <file>` | Restore from backup | `restore backup.bak` |
| `compress` | Run garbage collection | `compress` |
| `stats` | Show database statistics | `stats` |
| `list` | List all databases | `list` |

### Utility Commands
| Command | Description |
|---------|-------------|
| `help` | Show help information |
| `exit` or `quit` | Exit the CLI |

## Error Handling

The CLI provides clear error messages for common issues:

```bash
# Invalid command
restbadger> invalid_command
❌ Unknown command: INVALID_COMMAND. Type 'help' for available commands.

# Missing parameters
restbadger> insert
❌ Usage: insert <key> <value1> [value2] ... [ttl:<seconds>]

# Server connection error
❌ Error connecting to server: connection refused

# Invalid encryption key
restbadger> encrypt "short-key"
❌ Encryption key must be exactly 32 bytes (got 9)
```

## Configuration File

### Location
The CLI stores configuration in `cli-config.json` in the current directory.

### Structure
```json
{
  "server_url": "http://localhost:3308",
  "apikey": "gorms",
  "default_database": "default", 
  "master_key": "RestBadger-Test-Key-32-bytes-lon"
}
```

### Manual Editing
You can manually edit the configuration file, but changes require restarting the CLI.

## Tips and Best Practices

### Database Organization
```bash
# Organize by purpose
restbadger> use users      # User data
restbadger> use products   # Product catalog  
restbadger> use sessions   # Session data with TTL
restbadger> use cache      # Temporary cache data
```

### Key Naming Conventions
```bash
# Use prefixes for organization
restbadger> insert user_123 "John" "Doe"
restbadger> insert product_456 "Laptop" 999.99
restbadger> insert session_abc "token123" ttl:3600
```

### Encryption Best Practices
```bash
# Use strong 32-byte keys
restbadger> encrypt "a-very-strong-32-byte-key-here12"

# Different keys for different databases
restbadger> use vault
restbadger> encrypt "vault-specific-key-32-bytes-here"
```

### TTL Usage
```bash
# Short TTL for temporary data
restbadger> insert otp_123 "verification" ttl:300    # 5 minutes

# Medium TTL for sessions  
restbadger> insert session_abc "token" ttl:3600      # 1 hour

# Long TTL for cache
restbadger> insert cache_data "result" ttl:86400     # 24 hours
```

## Troubleshooting

### Common Issues

**Connection Refused**
```bash
❌ Error connecting to server: connection refused
```
- Ensure RestBadger server is running on the configured port
- Check server URL with `config show`

**Invalid API Key**
```bash
❌ Error: invalid apikey
```
- Verify API key with `config show`
- Update API key with `config apikey <new_key>`

**Encryption Key Error**
```bash
❌ Encryption key must be exactly 32 bytes
```
- Ensure encryption key is exactly 32 characters/bytes
- Use `encrypt off` to disable encryption

**Database Not Found**
```bash
❌ Error: database name empty
```
- Use `use <database>` to set active database
- Check current database with `config show`

### Debug Information
- Configuration is stored in `cli-config.json`
- Default server: `http://localhost:3308`
- Default API key: `gorms`
- Default database: `default`

## Requirements

- Go 1.18 or higher (for building)
- RestBadger server running and accessible
- Network connectivity to RestBadger server

## License

MIT License - see LICENSE file for details

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Support

For issues and questions:
- Check the troubleshooting section
- Verify RestBadger server is running
- Ensure network connectivity
- Open an issue on GitHub