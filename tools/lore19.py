"""One authored oral-history experiment. Local chronology only, no canon writes."""
import hashlib
import json
from pathlib import Path
import sys

PIN = "3bce5b5d67fadb20f4395008d7c03d42f6d0374d7920202409d6e60a58c11e57"


def generate(projection):
    """Refuse inputs other than the exact reviewed Orra water trajectory."""
    raw = json.dumps(projection, sort_keys=True, separators=(",", ":"), ensure_ascii=False,
                     allow_nan=False).encode()
    digest = hashlib.sha256(raw).hexdigest()
    if digest != PIN:
        raise ValueError("Expected the pinned Orra-10 Orra-11 1 100 3 19 water projection")

    def person(key, name, role, personality, scope):
        return dict(id=key, name=name, role=role, personality=personality, scope=scope)

    characters = [
        person("ila", "Ila Senn", "Station cistern keeper", "Exact about volumes. Quick to treat a forecast as a promise.", "Station tank, daily shortfall and guest count"),
        person("tor", "Tor Hal", "Guest from Orra-11", "A carpenter who reckons time by unfinished jobs. Hope makes his estimates generous.", "Station tap and his own return request"),
        person("ren", "Ren Olvi", "Orra-11 departure clerk", "Proud of an orderly queue. Takes a booking slip for proof of arrival.", "Orra-11 outbound desk only"),
        person("sil", "Sil Senn", "Station apprentice", "Collects family sayings and has a gift for making them rhyme.", "Ila’s station recollections"),
        person("pet", "Petra Hal", "Household recorder", "Suspicious of round numbers. Keeps uncomfortable details in the margin.", "Tor’s account of the tap and the wait"),
        person("dai", "Dai Mar", "Valley songkeeper", "Values a chorus the whole room can remember.", "The inherited pump song"),
        person("nai", "Nai Hal", "Joiner", "Quietly protective of the older family version.", "The household margin notes"),
        person("vel", "Vel Arin", "Well festival narrator", "Holds two incompatible endings in equal affection.", "Two surviving valley traditions"),
        person("uma", "Uma Kel", "Child at the well", "Fond of counting games. Invents explanations when the adults shrug.", "A single inherited refrain")
    ]

    def event(key, day, place, title, *paths):
        facts = []
        for field in paths:
            node = projection["days"][day-10]
            for part in field.split("/"):
                node = node[part]
            facts.append(dict(pointer=f"/days/{day-10}/{field}", value=node))
        return dict(id=key, day=day, place=place, title=title, facts=facts)

    events = [
        event("dry", 19, "Station", "An empty tank and 18 L unmet", "water", "shortage", "guests"),
        event("fill", 20, "Station", "24 L delivered and 6 L left after use", "deliveredWater", "water", "guests"),
        event("leave", 20, "Orra-11", "One person begins the trip to the station", "origins/Orra-11/outbound", "origins/Orra-11/home"),
        event("empty", 21, "Station", "Demand outstrips the remaining water", "water", "shortage", "guests"),
        event("wait", 26, "Station", "A return to Orra-11 is blocked", "origins/Orra-11/returnBlocked", "origins/Orra-11/reason", "fuel")
    ]

    def account(key, who, title, text, change, sources, parents="", conflicts=""):
        return dict(id=key, speaker=who, title=title, text=text, change=change,
                    events=sources.split(), parents=parents.split(), conflicts=conflicts.split())

    def era(year, stage, title, summary, *accounts):
        return dict(year=year, stage=stage, title=title, summary=summary,
                    accounts=[dict(a, grade=stage.upper()) for a in accounts])

    eras = [
        era(0, "Testimony", "The week of the freight run",
            "Three imagined witnesses disagree before the first retelling. Their statements span days 19–26.",
            account("gauge", "ila", "The chalk mark",
                    "Yesterday I owed the room eighteen litres. Today I rubbed out the debt. Twenty-four came in. Six left in the tank. I told the guest we could open the tap again tomorrow. I wish I had kept that last bit to myself.",
                    "Ila reports the day 20 gauge accurately. Her forecast overlooks the next day’s demand.", "dry fill"),
            account("tap", "tor", "Two mornings",
                    "I would swear the tank was full for two mornings. The second time I went down with my cup the tap coughed. I blamed the valve. Today they say there’s no fuel to take me home. I could have made the hinges by now.",
                    "Tor mistakes a dry tank for a broken valve. The projection records a blocked return without identifying the traveler.", "fill empty wait", conflicts="gauge"),
            account("ticket", "ren", "One clean line",
                    "One left today. I drew a line through the name and put the slip in the arrivals tray. It was such a short crossing. I suppose I ought to have waited for word.",
                    "Ren assumes arrival from departure. Her office cannot witness the station end of the journey.", "leave")),
        era(25, "Recollection", "What the children learned",
            "The departure slip drops out. Two households keep incompatible accounts of the water.",
            account("song", "sil", "Six for the morning",
                    "Grandmother sang it while she wound the handle. Eighteen owing, six to spare. Six for the morning, cups for the square. I always thought the last six were a gift.",
                    "A forecast becomes a remembered promise. The rhyme and kinship are fictional.", "dry fill", "gauge"),
            account("margin", "pet", "A note in the hinge book",
                    "Tor said the water lasted two days. Then why does he keep telling us about that empty cup? I wrote both versions down. He was clearer about the fuel. There was none for the way back.",
                    "The contradiction remains visible. The exact dates disappear.", "fill empty wait", "tap", "song")),
        era(100, "Legend", "The cup and the hinge",
            "The original debt is gone. One tradition makes a hero of the keeper. The other remembers the traveler.",
            account("feast", "dai", "The keeper’s six",
                    "Six cups the keeper poured, and every cup filled six. By sunrise the whole square had drunk its fill.",
                    "Litres become cups. Multiplication and the feast are embellishments.", "fill", "song"),
            account("hinge", "nai", "A door left swinging",
                    "Our joiner carried an empty cup to the gate. The gate had no hinges. He stayed to mend it, and that was why he missed the crossing.",
                    "A delayed return and an unfinished job merge. The lost fuel explanation becomes an act of choice.", "empty wait", "margin", "feast")),
        era(300, "Myth", "The bargain at the well",
            "The two stories meet in a ritual. The failed tap disappears along with the name of the settlement.",
            account("bargain", "vel", "The keeper of crossings",
                    "When the valley was a bowl of dust, the keeper opened her hand and water ran between six fingers. In payment the well asked for a traveler. Some say he offered himself. Some say she shut the gate.",
                    "The keeper and the well acquire powers. A delivery and a delay become a bargain. Neither ending establishes the traveler’s fate.", "fill wait", "feast hinge", "feast hinge")),
        era(800, "Fragment", "A game with six stones",
            "Only the number and a water image survive. The players have forgotten the journey, the dispute and the bargain.",
            account("stones", "uma", "Count them back",
                    "Six in the well, six in the hand. Skip one stone and you have to start again. Why six? That’s how many fit in my pocket.",
                    "The child's explanation is invented. Even the link to the shipment is visible only to the author.", "fill", "bargain"))
    ]
    return dict(schema="lore19", title="Six for the Morning",
                subtitle="A fictional oral history of a simulated water delivery. Evidence links belong to the author. No speaker can see the simulation ledger.",
                model=projection["model"], query=projection["query"].copy(),
                projection_sha256=digest, characters=characters, events=events, eras=eras)


if __name__ == "__main__":
    try:
        print(json.dumps(generate(json.loads(Path(sys.argv[1]).read_bytes())), ensure_ascii=False))
    except (ValueError, OSError, IndexError) as error:
        raise SystemExit(str(error))
