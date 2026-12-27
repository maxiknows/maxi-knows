# ¿Who Knows? - Legacy Flask application

This directory contains the original WhoKnows search engine, described in the inherited README as an application from 2009 built with Python 2.7 and Flask 0.5. It was partially modernised to Python 3 before being replaced by the Go application.

**Status:** Historical reference only. The final MaxiKnows application uses Go and PostgreSQL. See the [main README](../README.md) for the current system and local development instructions.

**Warning:** The legacy application intentionally contains problems and vulnerabilities. Do not deploy it in production or connect it to real user data. The Python 3 upgrade did not resolve all security or functional issues.

## Python 3 modernisation

The group used Python 3.12 in a virtual environment managed with `uv` to convert the legacy code using `2to3`. Python 3.14 was unsuitable for this conversion because `lib2to3` was no longer available.

The original dependency version pins were removed. The [requirements file](backend/requirements.txt) now lists Flask, Jinja2, Werkzeug and setuptools without fixed versions. The [Makefile](Makefile) and [restart script](run_forever.sh) were updated to use `python3`. The shell script was also adjusted to quote its input path and preserve the exit code when the Python process fails.

These changes are historical; compatibility with currently available dependency versions has not been verified. See [Choices and challenges](../docs/choices-and-challenges.md) for the original decisions and lessons.

## Installation (legacy reference)

The original installation instructions used `pip install -r requirements.txt` and recommended `pip install -r requirements.txt --upgrade` because the dependencies were outdated.

In the retained directory layout, the requirements file is under `backend/`. From `legacy-python/`, dependency installation in an isolated Python environment would therefore use:

```bash
python3 -m pip install -r backend/requirements.txt
```

This installs unpinned dependencies and is not a verified, reproducible environment. The historical Python 3.12 environment is a reference, not a guarantee of compatibility.

## Database initialisation (legacy reference)

The original README used the following command:

```bash
make init
```

The retained Makefile now defines this target using `PYTHONPATH=backend python3 -c "from app import init_db; init_db()"`.

However, the legacy [application](backend/app.py) still references a SQLite database through a relative filesystem path and expects a `schema.sql` file for initialisation. The schema file is not present in the available repository export. Database initialisation and path resolution have not been verified in the final repository layout.

Do not run the initialisation command against an existing database or use production backups for legacy experiments. The current PostgreSQL database is not compatible with this legacy application.

Windows does not normally include Make by default; the Makefile commands use Unix-style shell syntax.

## Running the application (legacy reference)

The original application used a development server on port `8080`. The retained Makefile still defines:

```bash
make run
```

Its underlying command, from `legacy-python/`, is now:

```bash
python3 ./backend/app.py
```

The previous `python2 app.py` command belongs to the original Python 2 implementation and is no longer applicable to the retained layout.

The Flask code binds to all network interfaces. These commands are retained to document the previous setup, not as verified startup instructions. Any future experiment must use an isolated environment with disposable data and no public network exposure.

## Testing the application (legacy reference)

The original README documented `make test` and `python2 ./app_tests.py`. The retained Makefile now defines:

```bash
make test
```

The equivalent command in a Unix-style shell, from `legacy-python/`, is:

```bash
PYTHONPATH=backend python3 ./backend/app_tests.py
```

The [legacy tests](backend/app_tests.py) were not fully repaired during the modernisation. In particular:

- `tearDown()` calls `unlink()` on the temporary file object, which does not provide that method.
- `setUp()` assigns `app.DATABASE`, whereas the retained application uses `DATABASE_PATH`. Consequently, the intended temporary database isolation is not guaranteed.
- `test_search()` is an empty test placeholder.

Do not run these tests against real data. Their current results have not been verified. The Go integration tests, [Playwright end-to-end tests](../docs/playwright-e2e-testing.md) and smoke tests replaced the legacy test approach for the final application; they are described in [CI/CD](../docs/ci-cd.md).
