"""Platform example: content.deck.ready goes through outbox, JetStream, inbox."""

import subprocess
import time
from pathlib import Path

COMPOSE_FILE = Path(__file__).resolve().parents[2] / "docker-compose.yml"


def _psql(sql: str) -> str:
    result = subprocess.run(
        [
            "docker",
            "compose",
            "-p",
            "kvartirnik",
            "-f",
            str(COMPOSE_FILE),
            "exec",
            "-T",
            "content-db",
            "psql",
            "-U",
            "content",
            "-d",
            "content",
            "-tAc",
            sql,
        ],
        check=True,
        capture_output=True,
        text=True,
    )
    return result.stdout.strip()


def test_content_deck_ready_is_published_and_inboxed() -> None:
    deadline = time.monotonic() + 30
    published = ""
    inbox_n = ""
    while time.monotonic() < deadline:
        published = _psql(
            "SELECT count(*) FROM outbox "
            "WHERE event_type = 'content.deck.ready' AND published_at IS NOT NULL"
        )
        inbox_n = _psql(
            "SELECT count(*) FROM inbox i "
            "JOIN outbox o ON o.id = i.event_id "
            "WHERE o.event_type = 'content.deck.ready'"
        )
        if published == "1" and inbox_n == "1":
            break
        time.sleep(0.5)

    assert published == "1"
    assert inbox_n == "1"
    assert _psql("SELECT count(*) FROM outbox WHERE event_type = 'content.deck.ready'") == "1"
