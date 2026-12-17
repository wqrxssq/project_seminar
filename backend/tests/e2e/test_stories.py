import httpx

DISPLAY_ORDER = ["utilities", "electricity_modes", "insurance", "registration"]


def test_list_returns_four_stories_in_display_order(content: httpx.Client) -> None:
    resp = content.get("/v1/stories")

    assert resp.status_code == 200
    stories = resp.json()["stories"]
    assert [s["id"] for s in stories] == DISPLAY_ORDER
    assert all(s["title"] and s["body"] for s in stories)


def test_get_one_story_matches_list(content: httpx.Client) -> None:
    listed = {s["id"]: s for s in content.get("/v1/stories").json()["stories"]}

    resp = content.get("/v1/stories/insurance")

    assert resp.status_code == 200
    assert resp.json() == listed["insurance"]


def test_unknown_story_is_404_with_error_body(content: httpx.Client) -> None:
    resp = content.get("/v1/stories/taxes")

    assert resp.status_code == 404
    assert resp.json()["error"]["code"] == "story_not_found"


def test_stories_are_read_only(content: httpx.Client) -> None:
    resp = content.post("/v1/stories", json={"id": "taxes"})

    assert resp.status_code in (404, 405)
