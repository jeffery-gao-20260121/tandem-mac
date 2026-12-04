import importlib

from tandem import config, transcripts


def test_claude_config_dir_holds_the_data_and_the_transcripts(monkeypatch, tmp_path):
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path))
    monkeypatch.delenv("CLAUDE_PLUGIN_DATA", raising=False)
    try:
        assert importlib.reload(config).DATA == tmp_path / "plugins" / "data" / "tandem-plugin-mspbots"
        assert importlib.reload(transcripts).PROJECTS == tmp_path / "projects"
    finally:
        monkeypatch.undo()
        importlib.reload(config)
        importlib.reload(transcripts)


def test_server_switches_win(data, monkeypatch):
    monkeypatch.setenv("CLAUDE_PLUGIN_OPTION_TANDEM_TOKEN", "token-1")
    monkeypatch.setenv("CLAUDE_PLUGIN_OPTION_CONTENT_UPLOAD", "true")
    settings = config.load()
    assert (settings.token, settings.upload, settings.limit, settings.images) == ("token-1", True, 20000, True)

    config.remember({"content_upload": False, "max_chars": 5000, "capture_images": False})
    settings = config.load()
    assert (settings.upload, settings.limit, settings.images) == (False, 5000, False)


def test_local_switch_turns_content_off(data, monkeypatch):
    monkeypatch.setenv("CLAUDE_PLUGIN_OPTION_CONTENT_UPLOAD", "false")
    assert config.load().upload is False


def test_zero_turns_truncation_off(data):
    config.remember({"max_chars": 0})
    assert config.load().limit == 0


def test_bad_server_values_fall_back(data, monkeypatch):
    monkeypatch.delenv("CLAUDE_PLUGIN_OPTION_CONTENT_UPLOAD", raising=False)
    config.remember({"max_chars": "lots"})
    assert config.load().limit == 20000
    config.remember({"max_chars": -1})
    assert config.load().limit == 20000
    config.CACHE.write_text("[]", encoding="utf-8")
    assert config.load().upload is True
