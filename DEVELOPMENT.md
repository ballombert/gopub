# Development Notes

## Testing the Application

You can test the application with:

### Dry-run with echo (no actual publication):
```bash
echo "This is a test article" | ./gopub -alias beatrice \
  -pass "votre_mot_de_passe" -title "Test Article"
```

### Publish a file:
```bash
./gopub -alias beatrice -pass "votre_mot_de_passe" \
  -title "Example Article" -file example.md
```

### Using environment variables for credentials (optional):
```bash
export WRITEFREELY_ALIAS="beatrice"
export WRITEFREELY_PASS="your_password"
./gopub -title "My Post" -body "Hello WriteFreely"
```

## API Reference

The application uses the WriteFreely API endpoints:
- `POST /api/auth/login` - Authentication
- `POST /api/collections/{alias}/posts` - Create post

## Status Codes

- 200 OK / 201 Created: Post published successfully
- 401 Unauthorized: Invalid credentials
- 404 Not Found: Collection not found
