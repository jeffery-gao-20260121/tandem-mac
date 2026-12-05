import json


def test_own_keeps_only_the_rows_a_fork_wrote(tmp_path):
    from tandem import transcripts

    inherited = [
        {"type": "user", "message": {"role": "user", "content": "audit everything"}},
        {"type": "assistant", "message": {"role": "assistant", "content": [{"type": "tool_use", "id": "toolu_fork", "name": "Agent", "input": {}}]}},
    ]
    task = {"type": "user", "message": {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "toolu_fork", "content": "forked"}, {"type": "text", "text": "audit the units page"}]}}
    work = {"type": "assistant", "message": {"role": "assistant", "content": [{"type": "text", "text": "Done."}]}}
    rows = [*inherited, task, work]
    path = tmp_path / "agent-fork.jsonl"
    meta = tmp_path / "agent-fork.meta.json"

    meta.write_text(json.dumps({"isFork": True, "toolUseId": "toolu_fork"}), encoding="utf-8")
    assert transcripts.own(path, rows) == [{**task, "message": {**task["message"], "content": [{"type": "text", "text": "audit the units page"}]}}, work]
    assert transcripts.own(path, [task, work]) == [task, work]
    assert transcripts.own(path, None) is None

    meta.write_text(json.dumps({"toolUseId": "toolu_fork"}), encoding="utf-8")
    assert transcripts.own(path, rows) == rows
    assert transcripts.own(tmp_path / "agent-other.jsonl", rows) == rows
