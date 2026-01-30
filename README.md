# Opscribe

> 📄 Open-source document management platform with AI-powered assistance

Opscribe helps IT teams and organizations manage technical documentation, runbooks, and troubleshooting guides with built-in AI capabilities for document generation and research.

## ✨ Features

- 📝 **Rich Document Editor** - Markdown + WYSIWYG with real-time saving
- 🏢 **Multi-tenant Organizations** - Isolated workspaces for teams
- 🔐 **Role-based Access Control** - Admin, Editor, Viewer roles with custom permissions
- 🤖 **AI Assistant** - Document generation, research, and Q&A over your docs
- 🔍 **Semantic Search** - Find documents using natural language
- 📚 **Version History** - Track changes with diff viewer
- 🐳 **Self-hosted** - Run on your own infrastructure with Docker

## 🚀 Quick Start

### Prerequisites

- Docker & Docker Compose
- Node.js 20+ (for development)
- Go 1.22+ (for development)

### Run with Docker

```bash
# Clone the repository
git clone https://github.com/yourusername/opscribe.git
cd opscribe

# Start all services
docker compose up -d

# Open http://localhost:3000
```

### Development Setup

```bash
# Install dependencies
npm install

# Start development servers
npm run dev

# Or run individually
npm run dev:web   # Frontend on :3000
npm run dev:api   # Backend on :8080
```

## 🏗️ Project Structure

```
opscribe/
├── apps/
│   ├── web/          # Next.js frontend
│   └── api/          # Go backend
├── packages/
│   └── shared/       # Shared TypeScript types
├── docker/           # Docker configurations
└── docs/             # Documentation
```

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| Frontend | Next.js 14, TypeScript, shadcn/ui, Tailwind CSS |
| Backend | Go, Fiber, SQLC |
| Database | PostgreSQL 16 + pgvector |
| AI | OpenAI, Anthropic, Ollama (bring your own API key) |

## 📄 License

MIT License - See [LICENSE](LICENSE) for details.

## 🤝 Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) first.
