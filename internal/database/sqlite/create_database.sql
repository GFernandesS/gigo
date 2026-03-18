CREATE TABLE IF NOT EXISTS Templates (
    id TEXT PRIMARY KEY,
    content TEXT
);

INSERT INTO Templates (id, content) VALUES (
    'go',
    '*
# But not these files...
!/.gitignore

!*.go
!go.sum
!go.mod

!README.md
!LICENSE

# !Makefile

# ...even if they are in subdirectories
!*/'
                                           );
