# .gitignore Configuration Guide

This document explains the comprehensive `.gitignore` file configuration for the Salary Advance Loan Service project.

## 📁 File Structure

The `.gitignore` file is organized into logical sections for better maintainability:

### 1. **Go Language** (`# Go Language`)
- **Binaries**: `*.exe`, `*.dll`, `*.so`, `*.dylib`, `*.test`, `*.out`
- **Build directories**: `/bin/`, `/build/`, `/dist/`, `/out/`
- **Dependencies**: `vendor/`
- **Go workspace**: `go.work`, `go.work.sum`
- **Build cache**: `.cache/`

### 2. **Project Specific** (`# Project Specific`)
- **Application binary**: `salary-advance-loan-service`
- **Logs**: `logs/`, `*.log`
- **Database files**: `*.db`, `*.sqlite`, `*.sqlite3`
- **Configuration**: `.env*` files (except examples)
- **Data files**: Excludes most data files but keeps essential ones:
  - ✅ `customers.json` (kept)
  - ✅ `sample_customers.csv` (kept)
  - ✅ `transactions.json` (kept)

### 3. **IDE and Editor Files** (`# IDE and Editor Files`)
- **VS Code**: `.vscode/` (with selective inclusion of useful configs)
- **GoLand/IntelliJ**: `.idea/`, `*.iml`, `*.ipr`, `*.iws`
- **Vim**: `*.swp`, `*.swo`, `*~`, `.netrwhist`
- **Emacs**: Various emacs temporary files
- **Sublime Text**: `*.sublime-workspace`, `*.sublime-project`

### 4. **Operating System Files** (`# Operating System Files`)
- **macOS**: `.DS_Store`, `.AppleDouble`, `.LSOverride`, etc.
- **Windows**: `Thumbs.db`, `ehthumbs.db`, `desktop.ini`, etc.
- **Linux**: `*~`, `.fuse_hidden*`, `.directory`, etc.
- **WSL**: `*.wsl`

### 5. **Docker** (`# Docker`)
- **Docker volumes**: `docker-data/`
- **Compose overrides**: `docker-compose.override.yml`, `docker-compose.local.yml`

### 6. **Testing and Coverage** (`# Testing and Coverage`)
- **Coverage files**: `coverage.out`, `coverage.html`, `coverage.xml`
- **Test results**: `test-results/`, `junit.xml`
- **Benchmarks**: `*.bench`

### 7. **Package Managers** (`# Package Managers`)
- **Node.js**: `node_modules/`, `npm-debug.log*`, `yarn.lock`
- **Python**: `__pycache__/`, `*.pyc`, `venv/`, etc.

### 8. **Security and Secrets** (`# Security and Secrets`)
- **Environment files**: `.env*` (except `.env.example`)
- **SSH keys**: `*.pem`, `*.key`, `id_rsa*`, `id_ed25519*`
- **Certificates**: `*.crt`, `*.cer`, `*.p12`, `*.pfx`

### 9. **Temporary and Cache Files** (`# Temporary and Cache Files`)
- **Temporary files**: `*.tmp`, `*.temp`, `*.swp`, `*.swo`, `*.bak`
- **Cache directories**: `.cache/`, `cache/`, `tmp/`, `temp/`

### 10. **Archives and Compressed Files** (`# Archives and Compressed Files`)
- **Compressed files**: `*.7z`, `*.dmg`, `*.gz`, `*.zip`, `*.tar.gz`

### 11. **Documentation Build** (`# Documentation Build`)
- **Generated docs**: `docs/build/`, `docs/_build/`, `site/`

### 12. **CI/CD** (`# CI/CD`)
- **GitHub Actions**: `.github/workflows/*.yml.bak`
- **GitLab CI**: `.gitlab-ci-local/`

### 13. **Monitoring and Profiling** (`# Monitoring and Profiling`)
- **Profiling data**: `*.prof`, `*.pprof`, `cpu.prof`, `mem.prof`

### 14. **Miscellaneous** (`# Miscellaneous`)
- **Jupyter**: `.ipynb_checkpoints/`
- **Large files**: `*.large`, `*.big`
- **Backup files**: `*.backup`, `*.bak`, `*.old`

## 🔧 Customization

### Adding Project-Specific Ignores

Add your project-specific files to ignore at the end of the file:

```gitignore
# Project specific ignores
# Add any project-specific files to ignore here

# Custom build outputs
/my-custom-build/
/custom-dist/

# Project-specific logs
/application-logs/
/debug-logs/

# Custom data files
/my-data/
/temp-data/
```

### Environment-Specific Ignores

You can create environment-specific gitignore files:

```bash
# Development-specific ignores
echo "*.dev" >> .gitignore.dev

# Production-specific ignores
echo "*.prod" >> .gitignore.prod
```

### Selective Inclusion

Use `!` to include files that would otherwise be ignored:

```gitignore
# Ignore all .log files
*.log

# But keep important logs
!important.log
!error.log
```

## 📋 Best Practices

### 1. **Keep Essential Files**
- ✅ Configuration examples (`.env.example`)
- ✅ Documentation files
- ✅ Essential data files for the project
- ✅ Build scripts and deployment files

### 2. **Ignore Sensitive Data**
- ❌ Environment files with secrets (`.env`)
- ❌ SSH keys and certificates
- ❌ Database files with real data
- ❌ Log files with sensitive information

### 3. **Ignore Generated Files**
- ❌ Build artifacts and binaries
- ❌ Generated documentation
- ❌ Test coverage reports
- ❌ Temporary and cache files

### 4. **Ignore IDE Files**
- ❌ IDE-specific configuration
- ❌ Editor temporary files
- ❌ OS-specific files

## 🚀 Usage Examples

### Check What's Ignored
```bash
# Check if a file is ignored
git check-ignore -v filename

# Check all ignored files
git status --ignored
```

### Force Add Ignored Files
```bash
# Force add a file that's normally ignored
git add -f filename

# Force add all files (including ignored ones)
git add -f .
```

### Clean Ignored Files
```bash
# Remove all ignored files from working directory
git clean -fdX

# Dry run to see what would be removed
git clean -fdXn
```

## 🔍 Troubleshooting

### Common Issues

#### 1. **File Still Tracked After Adding to .gitignore**
```bash
# Remove from tracking but keep in working directory
git rm --cached filename

# Remove from tracking and working directory
git rm filename
```

#### 2. **Need to Ignore Already Tracked Files**
```bash
# Remove from tracking
git rm --cached filename

# Add to .gitignore
echo "filename" >> .gitignore

# Commit the changes
git add .gitignore
git commit -m "Add filename to .gitignore"
```

#### 3. **Check .gitignore Syntax**
```bash
# Validate .gitignore syntax
git check-ignore -v --no-index filename
```

## 📚 Additional Resources

- [Git Documentation - .gitignore](https://git-scm.com/docs/gitignore)
- [GitHub .gitignore Templates](https://github.com/github/gitignore)
- [Gitignore.io](https://www.gitignore.io/) - Generate .gitignore files

## 🔄 Maintenance

### Regular Updates
1. **Review quarterly** - Check if new file types need to be ignored
2. **Update IDE patterns** - Add new IDE/editor file patterns
3. **Clean up** - Remove patterns that are no longer needed
4. **Test changes** - Verify that important files aren't accidentally ignored

### Version Control
- **Commit .gitignore changes** - Always commit .gitignore updates
- **Document changes** - Add comments for complex patterns
- **Review with team** - Ensure team members understand changes

This comprehensive `.gitignore` configuration ensures that only the necessary files are tracked in version control while keeping the repository clean and secure.
