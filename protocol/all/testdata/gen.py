"""Builds registries.json.gz, the game's registries per release, for
registries_test.go. Run from this folder: python3 -I gen.py [cache dir].

26.x comes from the reports of the official data generator, given as
"--jar DIR" with DIR/srv-V/gen/reports and DIR/srv-V/versions/V/server-V.jar
(see tools/gen26); "--only-jar" keeps the rest of the existing file.

The numbers and names of the earlier ones come from github.com/PrismarineJS/minecraft-data (data/pc,
with common/legacy.json for the names of before 1.13), sound names from the
sounds.json of each release's asset index at Mojang."""

import gzip, json, os, sys, tempfile, urllib.request, zipfile

args = sys.argv[1:]
only_jar = "--only-jar" in args
if only_jar:
    args.remove("--only-jar")
jar = None
if "--jar" in args:
    i = args.index("--jar")
    jar = args[i + 1]
    del args[i:i + 2]
if only_jar and not jar:
    sys.exit("--only-jar needs --jar DIR")
cache = args[0] if args else tempfile.mkdtemp()
MCD = "https://raw.githubusercontent.com/PrismarineJS/minecraft-data/master/data/"


def fetch(url, name):
    path = os.path.join(cache, name)
    if not os.path.exists(path):
        os.makedirs(os.path.dirname(path), exist_ok=True)
        data = urllib.request.urlopen(url, timeout=60).read()
        with open(path, "wb") as f:
            f.write(data)
    with open(path, "rb") as f:
        return json.load(f)


# release, protocols, minecraft-data folder, release of the sounds
RELEASES = [
    ("1.7", [4, 5], "1.7", "1.7.10"),
    ("1.8", [47], "1.8", "1.8.9"),
    ("1.9", [107, 108, 109], "1.9", "1.9"),
    ("1.9.4", [110], "1.9", "1.9.4"),
    ("1.10", [210], "1.10", "1.10.2"),
    ("1.11", [315, 316], "1.11", "1.11.2"),
    ("1.12", [335, 338, 340], "1.12", "1.12.2"),
    ("1.13", [393], "1.13", "1.13"),
    ("1.13.2", [401, 404], "1.13.2", "1.13.2"),
    ("1.14.4", [477, 480, 485, 490, 498], "1.14.4", "1.14.4"),
    ("1.15.2", [573, 575, 578], "1.15.2", "1.15.2"),
    ("1.16.1", [735, 736], "1.16.1", "1.16.1"),
    ("1.16.5", [751, 753, 754], "1.16.2", "1.16.5"),
    ("1.17", [755, 756], "1.17", "1.17.1"),
    ("1.18", [757, 758], "1.18", "1.18.2"),
    ("1.19", [759], "1.19", "1.19"),
    ("1.19.2", [760], "1.19.2", "1.19.2"),
    ("1.19.3", [761], "1.19.3", "1.19.3"),
    ("1.19.4", [762], "1.19.4", "1.19.4"),
    ("1.20.1", [763], "1.20", "1.20.1"),
    ("1.20.2", [764], "1.20.2", "1.20.2"),
    ("1.20.4", [765], "1.20.3", "1.20.4"),
    ("1.20.6", [766], "1.20.5", "1.20.6"),
    ("1.21.1", [767], "1.21.1", "1.21.1"),
    ("1.21.3", [768], "1.21.3", "1.21.3"),
    ("1.21.4", [769], "1.21.4", "1.21.4"),
    ("1.21.5", [770], "1.21.5", "1.21.5"),
    ("1.21.6", [771], "1.21.6", "1.21.6"),
    ("1.21.8", [772], "1.21.8", "1.21.8"),
    ("1.21.10", [773], "1.21.9", "1.21.10"),
    ("1.21.11", [774], "1.21.11", "1.21.11"),
]

JAR_RELEASES = [("26.1.2", [775]), ("26.2", [776]), ("26.3", [777]), ("26.4", [778]), ("26.4.1", [779])]


def from_jar(version, protocols):
    server = os.path.join(jar, "srv-" + version)
    reports = os.path.join(server, "gen", "reports")
    with open(os.path.join(reports, "registries.json"), "rb") as f:
        registries = json.load(f)
    with open(os.path.join(reports, "blocks.json"), "rb") as f:
        report = json.load(f)

    def numbers(registry):
        return {n.removeprefix("minecraft:"): e["protocol_id"]
                for n, e in registries["minecraft:" + registry]["entries"].items()}

    blocks = []
    for name, b in report.items():
        states = sorted(b["states"], key=lambda s: s["id"])
        # The report does not list the properties in the order the states
        # count them: the slowest one is the first to stay the longest.
        props = []
        for k in b.get("properties", {}):
            values = [s["properties"][k] for s in states]
            stride = next((i for i, v in enumerate(values) if v != values[0]), len(values))
            props.append((stride, k, list(dict.fromkeys(values))))
        blocks.append({"name": name.removeprefix("minecraft:"), "min": states[0]["id"], "max": states[-1]["id"],
                       "props": [[k, v] for _, k, v in sorted(props, key=lambda p: -p[0])]})
    with zipfile.ZipFile(os.path.join(server, "versions", version, f"server-{version}.jar")) as z:
        prefix = "data/minecraft/enchantment/"
        enchantments = sorted(n[len(prefix):-5] for n in z.namelist()
                              if n.startswith(prefix) and n.endswith(".json"))
    return {"release": version, "protocols": protocols,
            "sounds": sorted(numbers("sound_event")),
            "effects": sorted(numbers("mob_effect").values()),
            "blocks": sorted(blocks, key=lambda b: b["min"]),
            "items": numbers("item"), "particles": numbers("particle_type"),
            "enchantments": {n: i for i, n in enumerate(enchantments)},
            "entities": [[n, i, i, "mob"] for n, i in sorted(numbers("entity_type").items(), key=lambda e: e[1])]}


def write(out):
    if jar:
        out = [r for r in out if r["protocols"][0] < 775] + [from_jar(*r) for r in JAR_RELEASES]
    with gzip.GzipFile("registries.json.gz", "wb", mtime=0) as f:
        f.write(json.dumps(out, separators=(",", ":"), sort_keys=True).encode())


if only_jar:
    with gzip.open("registries.json.gz") as f:
        write(json.load(f))
    sys.exit()

paths = fetch(MCD + "dataPaths.json", "paths.json")["pc"]
legacy = fetch(MCD + "pc/common/legacy.json", "legacy.json")
manifest = fetch("https://piston-meta.mojang.com/mc/game/version_manifest_v2.json", "manifest.json")
urls = {v["id"]: v["url"] for v in manifest["versions"]}


def table(folder, kind):
    p = paths[folder].get(kind) or paths["1.16.2"][kind]
    return fetch(MCD + p + "/" + kind + ".json", p + "/" + kind + ".json")


def sounds(release):
    version = fetch(urls[release], f"mojang/{release}.json")
    index = fetch(version["assetIndex"]["url"], f"mojang/{release}-assets.json")
    h = index["objects"]["minecraft/sounds.json"]["hash"]
    return sorted(fetch(f"https://resources.download.minecraft.net/{h[:2]}/{h}", f"mojang/{release}-sounds.json"))


out = []
for release, protocols, folder, sound in RELEASES:
    flat = protocols[0] >= 393
    r = {"release": release, "protocols": protocols, "sounds": sounds(sound)}
    # Experimental content registers sounds its sounds.json does not name yet;
    # github.com/misode/mcmeta has the registry as the game reports it.
    if protocols[0] >= 763:
        url = f"https://raw.githubusercontent.com/misode/mcmeta/{release}-registries/sound_event/data.min.json"
        r["sounds"] = sorted(set(r["sounds"]) | set(fetch(url, f"mcmeta/{release}/sound_event.json")))
    blocks, items = table(folder, "blocks"), table(folder, "items")
    entities = table(folder, "entities")
    r["effects"] = [e["id"] for e in table(folder, "effects")]
    # Effects count from 0 since 1.20.2; minecraft-data may still count from 1.
    if protocols[0] >= 764 and min(r["effects"]) == 1:
        r["effects"] = [i - 1 for i in r["effects"]]
    if flat:
        r["blocks"] = [{"name": b["name"], "min": b["minStateId"], "max": b["maxStateId"],
                        "props": [[s["name"], s.get("values") or
                                   (["true", "false"] if s["type"] == "bool" else
                                    [str(i) for i in range(s["num_values"])])] for s in b["states"]]}
                       for b in blocks]
        r["items"] = {i["name"]: i["id"] for i in items}
        r["particles"] = {p["name"]: p["id"] for p in table(folder, "particles")}
        r["enchantments"] = {e["name"]: e["id"] for e in table(folder, "enchantments")}
    else:
        ids = {b["id"] for b in blocks}
        if release == "1.10":  # its list lacks what 1.10 added
            ids |= {213, 214, 215, 216, 217, 255}
        r["blockIDs"] = sorted(ids)
        known = {i["id"]: {v["metadata"] for v in i.get("variations", [])} | {0} for i in items}
        for b in blocks:  # items of blocks list their variants there
            if b["id"] in known:
                known[b["id"]] |= {v["metadata"] for v in b.get("variations", [])}
        for k in legacy["items"]:
            i, damage = map(int, k.split(":"))
            if i in known:
                known[i].add(damage)
        if 255 in ids:  # the structure block item, missing from its list
            known.setdefault(255, {0})
        if release == "1.11":  # 1.11.1 added the iron nugget
            known.setdefault(452, {0})
        known = {k: sorted(v) for k, v in known.items()}
        r["itemIDs"] = {str(k): v for k, v in sorted(known.items())}
        r["blockNames"] = {k: v for k, v in legacy["blocks"].items() if int(k.split(":")[0]) in ids}
        r["itemNames"] = {k: v for k, v in legacy["items"].items() if int(k.split(":")[0]) in known}
        r["particleIDs"] = [p["id"] for p in table(folder, "particles")]
        r["enchantments"] = {e["name"]: e["id"] for e in table(folder, "enchantments")}
    # minecraft-data repeats the list of 1.13 up to 1.16.
    if 477 <= protocols[0] < 763:
        r["enchantments"].update({"multishot": -1, "piercing": -1, "quick_charge": -1})
    if 735 <= protocols[0] < 763:
        r["enchantments"]["soul_speed"] = -1
    if release == "1.11":  # 1.11.1 added it
        r["enchantments"]["sweeping"] = 22
    r["entities"] = [[e["name"], e["id"], e.get("internalId", e["id"]), e.get("type", "")] for e in entities]
    out.append(r)

if not jar:  # keep the 26.x of the existing file
    with gzip.open("registries.json.gz") as f:
        out += [r for r in json.load(f) if r["protocols"][0] >= 775]
write(out)
