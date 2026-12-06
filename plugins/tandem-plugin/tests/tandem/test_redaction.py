import random
import string

import pytest
from tandem import redaction

ALPHANUMERIC = string.ascii_letters + string.digits


def sample(size: int, alphabet: str = ALPHANUMERIC) -> str:
    generator = random.Random(size)
    return "".join(generator.choice(alphabet) for _ in range(size))


ANTHROPIC = f"sk-ant-api03-{sample(93, ALPHANUMERIC + '_-')}AA"
OPENAI = f"sk-proj-{sample(74)}T3BlbkFJ{sample(74)}"
AWS = f"AKIA{sample(16, string.ascii_uppercase + '234567')}"
GITHUB = f"ghp_{sample(36)}"
JWT = f"ey{sample(30)}.ey{sample(40)}.{sample(43, ALPHANUMERIC + '_-')}"
KEY = "-----BEGIN OPENSSH PRIVATE KEY-----\n" + "\n".join(sample(70, ALPHANUMERIC + "+/") for _ in range(5)) + "\n-----END OPENSSH PRIVATE KEY-----"


@pytest.mark.parametrize(
    ("text", "secret"),
    [
        (f"export ANTHROPIC_API_KEY={ANTHROPIC}", ANTHROPIC),
        (f"OPENAI_API_KEY='{OPENAI}'", OPENAI),
        (f"aws_access_key_id = {AWS}", AWS),
        (f"git push https://x-access-token:{GITHUB}@github.com/acme/app.git", GITHUB),
        (f"session cookie {JWT}", JWT),
        (f"{KEY}\n", KEY),
        (f'config = {{"api_key": "{sample(32)}"}}', sample(32)),
    ],
)
def test_gitleaks_rules_redact_secrets(text, secret):
    redacted = redaction.scrub(text)
    assert secret not in redacted
    assert "[REDACTED:" in redacted


@pytest.mark.parametrize(
    ("text", "redacted"),
    [
        (f"DATABASE_URL=postgres://app:{sample(18, ALPHANUMERIC + '!*~')}@db:5432/app", "DATABASE_URL=postgres://app:[REDACTED:url-password]@db:5432/app"),
        (f"DB_PASSWORD={sample(9)}!{sample(3, string.digits)} psql", "DB_PASSWORD=[REDACTED:password] psql"),
        (f'{{"password": "{sample(10)}#1"}}', '{"password": "[REDACTED:password]"}'),
        (f"\u5bc6\u7801\u662f{sample(11)}7\uff0c\u7528\u6237\u540d admin", "\u5bc6\u7801\u662f[REDACTED:password]\uff0c\u7528\u6237\u540d admin"),
        (f"curl -H 'Authorization: Bearer {sample(40)}' https://api.example.com", "curl -H 'Authorization: Bearer [REDACTED:authorization]' https://api.example.com"),
        (f"Authorization: Basic {sample(24, ALPHANUMERIC + '+/')}=", "Authorization: Basic [REDACTED:authorization]"),
    ],
)
def test_own_rules_cover_passwords_and_headers(text, redacted):
    assert redaction.scrub(text) == redacted


@pytest.mark.parametrize(
    "text",
    [
        "git checkout 3f2a9c4e8b7d6a5f4e3d2c1b0a9f8e7d6c5b4a39",
        "request_id = 123e4567-e89b-12d3-a456-426614174000",
        "password = get_password()",
        "password = hashlib.sha256(raw).hexdigest()",
        "password: ${DB_PASSWORD}",
        "password: process.env.DB_PASSWORD",
        "password:\n  description: The user's password",
        "password: ********",
        "POSTGRES_PASSWORD: postgres",
        "PASSWORD_MIN_LENGTH = 12",
        "token = os.environ['GITHUB_TOKEN']",
        "postgres://localhost:5432/app",
        "ssh://git@github.com:22/acme/app.git",
        "headers: { Authorization: `Bearer ${token}` }",
        "Set the password in the settings page.",
        "\u5bc6\u7801\u662f\u5fc5\u586b\u9879",
    ],
)
def test_ordinary_text_stays(text):
    assert redaction.scrub(text) == text


def test_redact_walks_the_data_the_client_sends():
    data = {"messages": [{"role": "user", "content": f"push with {GITHUB}"}], "tools": ("Bash", GITHUB), "turns": 3, "final": True, "model": None}
    assert redaction.redact(data=data) == {
        "messages": [{"role": "user", "content": "push with [REDACTED:github-pat]"}],
        "tools": ["Bash", "[REDACTED:github-pat]"],
        "turns": 3,
        "final": True,
        "model": None,
    }


def test_a_slow_rule_raises_so_the_client_masks_the_field(monkeypatch):
    monkeypatch.setattr(redaction, "TIMEOUT", 0)
    with pytest.raises(TimeoutError):
        redaction.scrub(f"api_key = {sample(32)}")


def test_patterns_keep_go_semantics():
    assert redaction.compiled(r"key\z").search("a key")
    assert not redaction.compiled(r"key\z").search("key\n")
    assert redaction.compiled(r"\\z").search("\\z")
    assert redaction.compiled(r"a(?i)b").search("aB")
    assert not redaction.compiled(r"a(?i)b").search("Ab")


def test_allowlists_that_need_a_file_never_apply():
    assert not redaction.usable({"condition": "AND", "paths": ["x"], "regexes": ["y"]})
    assert not redaction.usable({"paths": ["x"]})
    assert redaction.usable({"paths": ["x"], "regexes": ["y"]})
