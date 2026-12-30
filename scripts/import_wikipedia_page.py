import argparse
import json
import os
from pathlib import Path

import psycopg


def import_page(page, database_url):
    attribution = (
        f"Source: Wikipedia contributors - {page['title']}. "
        f"{page['url']}. "
        "License: CC BY-SA 4.0 "
        "(https://creativecommons.org/licenses/by-sa/4.0/). "
        "Article text extracted; formatting removed."
    )

    content = attribution + "\n\n" + page["content"]

    with psycopg.connect(database_url) as conn:
        with conn.cursor() as cursor:
            cursor.execute(
                """
                INSERT INTO pages (
                    title, url, language, last_updated, content
                )
                VALUES (%s, %s, %s, CURRENT_TIMESTAMP, %s)
                ON CONFLICT DO NOTHING
                """,
                (
                    page["title"],
                    page["url"],
                    page["language"],
                    content,
                ),
            )

            if cursor.rowcount == 1:
                print(f"Imported: {page['title']}")
            else:
                print(f"Already exists: {page['title']}")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("json_file", type=Path)
    args = parser.parse_args()

    database_url = os.environ.get("IMPORT_DATABASE_URL")

    if not database_url:
        raise RuntimeError("IMPORT_DATABASE_URL is not set")

    page = json.loads(args.json_file.read_text(encoding="utf-8"))

    import_page(page, database_url)


if __name__ == "__main__":
    main()