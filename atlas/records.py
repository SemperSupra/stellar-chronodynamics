"""Fictional inscriptions and lossy readings, independent of atlas event truth.

All text is rendered in a common translation for the author. A law attests
to a rule written on this copy, never to obedience or later enforcement.
Recovery presumes physical discovery. Visibility and survival belong to
the caller. The wear and translation rules are synthetic controls.
"""
from hashlib import sha256


# Council, code, rule, attributed testimony, oral tradition.
_TRADITIONS = (
    ("Keepers of the Kilns", "Ember Articles",
     "Leave one furnace lit for the next arrival. No house may sell its heat.",
     "Our watch counted three vessels. Only two crews signed the roll.",
     "The third crew carried the dawn away in a sealed jar."),
    ("Assembly of Wells", "Water Charter",
     "Draw drinking water before tending the fields. Record every draw.",
     "The well clerk listed a dry season. The growers disputed the count.",
     "The oldest well remembers the names of all who drank from it."),
    ("Council Below the Ice", "Quiet Compact",
     "Silence the drills at the second bell. Keep the listening shaft open.",
     "The listeners logged a second signal. The drillers called it an echo.",
     "A sleeper beneath the ice answers every bell one winter late."),
)


def _identity(name):
    if not isinstance(name, str) or not name.strip():
        raise ValueError("nonempty name required")
    return name


def _year(value):
    if type(value) is not int:
        raise ValueError("integer atlas year required")
    return value


def make_record(civ, site, year, artifact_id):
    """Issue a dated site copy of a civilization's first code edition."""
    for name in (civ, site, artifact_id):
        _identity(name)
    _year(year)
    label = civ.casefold()
    index = next((i for i, words in enumerate(
        (("hot", "ember", "vey"), ("temperate", "goldilocks", "orra"), ("cold", "cryo", "niv")))
        if any(word in label for word in words)), None)
    if index is None:
        index = int(sha256(civ.encode()).hexdigest(), 16) % len(_TRADITIONS)
    council, code, rule, report, tale = _TRADITIONS[index]
    law = f"{code} §1. {rule}"
    history = f"Register of {site}. {report}"
    lore = f"As told at {site}. {tale}"
    heading = f"{council} of {civ} · {site} · copy {artifact_id} · year {year}"
    return dict(id=artifact_id, civ=civ, site=site, year=year,
                text="\n".join((heading, law, history, lore)),
                law=law, history=history, lore=lore, issuer=council,
                code=code, edition=1, grade="SYNTHETIC_INSCRIPTION",
                claims=dict(law="PRESCRIPTION", history="ATTRIBUTED_ACCOUNT",
                            lore="ORAL_TRADITION"),
                script="script-" + sha256(civ.encode()).hexdigest()[:12])


def recover(record, visitor, year):
    """Return only the visitor's reading, without embedding the author copy."""
    _identity(visitor)
    age = _year(year) - _year(record["year"])
    if age < 0:
        raise ValueError("reading predates inscription")
    native = visitor == record["civ"]
    # Fragmentary after 1 Myr. Foreign readers can only infer short glosses.
    damaged = age >= 1_000_000
    if native and not damaged:
        status, text = "READABLE", record["text"]
    else:
        status = "FRAGMENTARY" if damaged else "PARTIAL"
        width = (5 if native else 2) if damaged else 4
        lines = []
        for key in ("law", "history", "lore"):
            words = record[key].split()
            # Preserve a medial fragment, with explicit lacunae on both sides.
            start = max(1, (len(words) - width) // 2)
            lines.append(f"{key}{'' if native else '?'} […] " +
                         " ".join(words[start:start + width]) + " […]")
        text = "\n".join(lines)
    return dict(status=status, text=text, visitor=visitor, year=year,
                artifact_id=record["id"], script=record["script"],
                interpretation="TRANSCRIPTION" if native else "TENTATIVE_GLOSS")

