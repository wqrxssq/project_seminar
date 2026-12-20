import httpx

DISPLAY_ORDER = ["utilities", "electricity_modes", "insurance", "registration"]


def test_list_returns_four_stories_in_display_order(gateway: httpx.Client) -> None:
    resp = gateway.get("/v1/stories")

    assert resp.status_code == 200
    stories = resp.json()["stories"]
    assert [s["id"] for s in stories] == DISPLAY_ORDER
    assert all(s["title"] and s["body"] for s in stories)


def test_get_one_story_matches_list(gateway: httpx.Client) -> None:
    listed = {s["id"]: s for s in gateway.get("/v1/stories").json()["stories"]}

    resp = gateway.get("/v1/stories/insurance")

    assert resp.status_code == 200
    assert resp.json() == listed["insurance"]


def test_unknown_story_is_404_with_error_body(gateway: httpx.Client) -> None:
    resp = gateway.get("/v1/stories/taxes")

    assert resp.status_code == 404
    assert resp.json()["error"]["code"] == "story_not_found"


def test_stories_are_read_only(gateway: httpx.Client) -> None:
    resp = gateway.post("/v1/stories", json={"id": "taxes"})

    assert resp.status_code == 405


def test_content_http_does_not_serve_stories(content: httpx.Client) -> None:
    listed = content.get("/v1/stories")
    one = content.get("/v1/stories/insurance")

    assert listed.status_code != 200
    assert one.status_code != 200
