"""Fictional semantic drift over *visible* translated fragments only."""
import re

# Original translation, later usage, rival school. Deliberate false friends.
_SENSES = {
    "furnace": ("hearth", "reactor"), "lit": ("active", "consecrated"),
    "house": ("family", "guild"), "heat": ("energy", "hospitality"),
    "vessels": ("ships", "urns"), "crews": ("families", "work parties"),
    "crew": ("family", "work party"), "dawn": ("sunrise", "sacred flame"),
    "water": ("supplies", "rations"), "fields": ("gardens", "collectors"),
    "draw": ("withdrawal", "allocation"), "dry": ("rainless", "rationed"),
    "well": ("spring", "archive"), "names": ("identities", "debts"),
    "drills": ("borers", "exercises"), "bell": ("watch", "alarm"),
    "signal": ("message", "reflection"), "echo": ("reply", "interference"),
    "ice": ("frozen sea", "sealed vault"), "sleeper": ("ancestor", "machine"),
    "second": ("following", "repeated"), "listening": ("receiving", "sacred"),
    "season": ("cycle", "administration"), "count": ("total", "census"),
    "carried": ("transported", "inherited"), "arrival": ("visitor", "successor"),
}
_WORD = re.compile(r"\b[A-Za-z]+\b")


def interpret(text, author, reader, year_written, year_read):
    """Offer two hypotheses. Never reconstruct lacunae or consult hidden text."""
    if not isinstance(text, str) or not all(isinstance(x, str) and x.strip()
                                            for x in (author, reader)):
        raise ValueError("expected text and named parties")
    if type(year_written) is not int or type(year_read) is not int or year_read < year_written:
        raise ValueError("invalid chronology")
    years = year_read - year_written
    stage = int(years >= 500) + int(years >= 10000)
    foreign = author != reader
    # Contemporary native, inherited meaning, then semantic inversion.
    choice = min(2, stage + int(foreign))
    terms = sorted({w.lower() for w in _WORD.findall(text)} & _SENSES.keys())

    def render(index):
        def replace(match):
            token = match.group()
            senses = _SENSES.get(token.lower())
            if not index or not senses:
                return token
            word = senses[index-1]
            return word.capitalize() if token[0].isupper() else word
        return _WORD.sub(replace, text)

    primary = render(choice)
    rival = render(1 if choice == 2 else 2) if choice else primary
    return dict(gloss=primary, alternative=rival, disputed=primary != rival,
                terms=terms, author=author, reader=reader, elapsed_years=years,
                stage=("contemporary", "inherited", "archaic")[stage],
                foreign=foreign, grade="SYNTHETIC_READING")
