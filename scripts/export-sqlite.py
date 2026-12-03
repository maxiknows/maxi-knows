import csv
import os
import sqlite3
import sys
from pathlib import Path

# Read database path and export directory from arguments.
db_path = Path(sys.argv[1]).resolve()
export_dir = Path(sys.argv[2]).resolve()

# Restrict permissions on exported files on Linux.
os.umask(0o077)

export_dir.mkdir(parents=True, exist_ok=False)

# Open SQLite in read-only mode.
db = sqlite3.connect(db_path.as_uri() + "?mode=ro", uri=True)

queries = {
    "users": """
        SELECT id, username, email, password, must_change_password
        FROM users
    """,
    "pages": """
        SELECT title, url, language, last_updated, content
        FROM pages
    """,
    "sessions": """
        SELECT token_hash, user_id, expires_at
        FROM sessions
    """
}

try:
    # Read all data from the same database snapshot.
    db.execute("BEGIN")

    for table, query in queries.items():
        cursor = db.execute(query)
        rows = cursor.fetchall()

        with open(
            export_dir / f"{table}.csv",
            "w",
            encoding="utf-8",
            newline=""
        ) as file:
            writer = csv.writer(
                file,
                quoting=csv.QUOTE_ALL,
                lineterminator="\n"
            )

            writer.writerow([column[0] for column in cursor.description])
            writer.writerows(rows)

        print(f"Exported {len(rows)} rows from {table}")

    # Determine the next user ID.
    max_id = db.execute(
        "SELECT COALESCE(MAX(id), 0) FROM users"
    ).fetchone()[0]

    sequence = db.execute(
        "SELECT seq FROM sqlite_sequence WHERE name = 'users'"
    ).fetchone()

    next_id = max(max_id, sequence[0] if sequence else 0) + 1

    print(f"Next user ID: {next_id}")

    db.commit()

finally:
    db.close()