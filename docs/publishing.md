# Publishing Packages to Cupertino Registry

## Package Format

Cupertino packages are `.tar.gz` archives containing:
```
package/
├── package.json          # Required manifest
├── bin/executable        # Binaries
├── lib/library.so        # Libraries (optional)
└── share/man/man1/       # Documentation (optional)
```

## package.json Schema

```json
{
  "name": "package-name",
  "version": "1.0.0",
  "description": "Package description",
  "homepage": "https://example.com",
  "license": "MIT",
  "dependencies": {
    "git": ">=2.0.0"
  },
  "files": {
    "bin/hello": "bin/hello"
  }
}
```

## Creating a Package

### 1. Build Your Software
```bash
# Example: Go project
git clone https://github.com/example/tool
cd tool
go build -o bin/tool
```

### 2. Create Package Structure
```bash
mkdir -p pkg/tool-1.0.0/{bin,share/man/man1}
cp bin/tool pkg/tool-1.0.0/bin/
cp README.md pkg/tool-1.0.0/
cp man/tool.1 pkg/tool-1.0.0/share/man/man1/
```

### 3. Create package.json
```json
{
  "name": "tool",
  "version": "1.0.0",
  "description": "Command-line tool for X",
  "homepage": "https://github.com/example/tool",
  "license": "MIT",
  "files": {
    "bin/tool": "bin/tool",
    "share/man/man1/tool.1": "share/man/man1/tool.1"
  }
}
```

### 4. Create Tarball
```bash
cd pkg
tar -czf tool-1.0.0.tar.gz -C tool-1.0.0 .
```

### 5. Verify Structure
```bash
tar -tzf tool-1.0.0.tar.gz
# Should show:
# package.json
# bin/tool
# share/man/man1/tool.1
```

## Publishing to Registry

### Upload Package
```bash
curl -X POST http://registry.example.com/api/packages \
  -H "X-API-Key: your-admin-key" \
  -F 'metadata={"name":"tool","version":"1.0.0","description":"Command-line tool for X","homepage":"https://github.com/example/tool","license":"MIT","files":{"bin/tool":"bin/tool","share/man/man1/tool.1":"share/man/man1/tool.1"}}' \
  -F "file=@tool-1.0.0.tar.gz"
```

### Verify Upload
```bash
# Check package exists
curl http://registry.example.com/api/packages/tool

# Download package
curl -O http://registry.example.com/packages/tool-1.0.0.tar.gz
```

## Registry API

### Authentication
Include admin API key in requests:
```bash
# Header method
curl -H "X-API-Key: your-key" ...

# Bearer token method  
curl -H "Authorization: Bearer your-key" ...
```

### Endpoints
- `POST /api/packages` - Upload package
- `GET /api/packages` - List all packages
- `GET /api/packages/{name}` - Get package info
- `PUT /api/packages/{name}` - Update package metadata
- `DELETE /api/packages/{name}` - Delete package

## Best Practices

### Package Creation
1. Build from source rather than copying binaries
2. Use semantic versioning
3. Include documentation and license files
4. Test packages before publishing
5. Use static linking when possible

### Publishing
1. Verify package structure before upload
2. Never reuse version numbers
3. Include complete metadata
4. Test downloads after publishing
5. Document dependencies accurately

## Common Issues

### Upload Failures
- **Invalid metadata**: Check JSON syntax
- **File size**: Verify MAX_UPLOAD_SIZE limit
- **API key**: Ensure key is valid and has permissions
- **Duplicate version**: Cannot overwrite existing versions

### Package Structure
- **Missing package.json**: Must be at archive root
- **Wrong file paths**: Use relative paths in files mapping
- **Permissions**: Ensure binaries are executable in tarball