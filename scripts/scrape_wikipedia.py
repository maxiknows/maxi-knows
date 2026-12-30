import argparse
import json
import time
from urllib.parse import quote
from urllib.robotparser import RobotFileParser

import requests
from bs4 import BeautifulSoup


USER_AGENT = (
    "MaxiKnowsStudyBot/1.0 "
    "(https://github.com/maxiknows/maxi-knows)"
)


def scrape_article(title, language):
    base_url = f"https://{language}.wikipedia.org"
    url = f"{base_url}/wiki/{quote(title.replace(' ', '_'), safe='')}"

    headers = {"User-Agent": USER_AGENT}

    # Check robots.txt before scraping.
    robots = RobotFileParser()
    response = requests.get(
        f"{base_url}/robots.txt",
        headers=headers,
        timeout=10,
    )
    response.raise_for_status()
    robots.parse(response.text.splitlines())

    if not robots.can_fetch(USER_AGENT, url):
        raise RuntimeError("Scraping is not allowed by robots.txt")

    # Respect the website's resources.
    time.sleep(max(2, robots.crawl_delay(USER_AGENT) or 0))

    response = requests.get(
        url,
        headers=headers,
        timeout=15,
        allow_redirects=False,
    )

    if response.status_code != 200:
        raise RuntimeError(f"Unexpected HTTP status: {response.status_code}")

    soup = BeautifulSoup(response.text, "html.parser")
    heading = soup.select_one("#firstHeading")
    article = soup.select_one("#mw-content-text")

    if heading is None or article is None:
        raise RuntimeError("Article content not found")

    paragraphs = [
        p.get_text(" ", strip=True)
        for p in article.select("p")
    ]

    content = "\n".join(p for p in paragraphs if p)

    if not content:
        raise RuntimeError("Article contains no text")

    return {
        "title": heading.get_text(strip=True),
        "url": url,
        "language": language,
        "content": content,
    }


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("title")
    parser.add_argument("--language", choices=["en", "da"], default="en")
    args = parser.parse_args()

    page = scrape_article(args.title, args.language)
    print(json.dumps(page, ensure_ascii=False))


if __name__ == "__main__":
    main()