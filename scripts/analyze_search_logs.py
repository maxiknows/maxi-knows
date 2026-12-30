import argparse
import json
from collections import Counter
from pathlib import Path


def analyze_search_logs(file_path):
    searches = Counter()

    with file_path.open("r", encoding="utf-8") as file:
        for line in file:
            try:
                entry = json.loads(line)
            except json.JSONDecodeError:
                continue

            if not isinstance(entry, dict):
                continue

            if entry.get("msg") != "search" or entry.get("results") != 0:
                continue

            query = entry.get("query")
            language = entry.get("language")

            if not isinstance(query, str) or language not in ("en", "da"):
                continue

            query = query.strip().casefold()

            if query:
                searches[(language, query)] += 1

    return searches


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("log_file", type=Path)
    args = parser.parse_args()

    searches = analyze_search_logs(args.log_file)

    for (language, query), count in searches.most_common(20):
        print(f"{count:>4}  {language}  {query!r}")


if __name__ == "__main__":
    main()