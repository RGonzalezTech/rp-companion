import {useState, useEffect, useCallback} from "react";
import {AppService, type CharacterDTO} from "../../lib/api-adapter";

interface Props {
  selectedCharacterId: number | null;
  onChange: (character: CharacterDTO | null) => void;
  onManageCharacters: () => void;
}

export default function CharacterSelect({
  selectedCharacterId,
  onChange,
  onManageCharacters,
}: Props) {
  const [characters, setCharacters] = useState<CharacterDTO[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    AppService.GetCharacters()
      .then((chars) => {
        if (!cancelled) {
          setCharacters(chars ?? []);
          setLoading(false);
        }
      })
      .catch(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const handleSelect = useCallback(
    (e: React.ChangeEvent<HTMLSelectElement>) => {
      const val = e.target.value;
      if (val === "__manage__") {
        onManageCharacters();
        return;
      }
      if (val === "") {
        onChange(null);
        return;
      }
      const char = characters.find((c) => c.id === Number(val));
      onChange(char ?? null);
    },
    [characters, onChange, onManageCharacters],
  );

  if (loading) {
    return <div className="loading-state">Loading characters…</div>;
  }

  const selected = characters.find((c) => c.id === selectedCharacterId);

  return (
    <div className="character-select">
      <label htmlFor="character-dropdown">Character</label>
      <select
        id="character-dropdown"
        value={selectedCharacterId ?? ""}
        onChange={handleSelect}
      >
        <option value="">-- Select a character --</option>
        {characters.map((c) => (
          <option key={c.id} value={c.id}>
            {c.name}
          </option>
        ))}
        <option value="__manage__">Manage Characters…</option>
      </select>
      {selected && (
        <div className="selected-character">
          {selected.name} — {selected.race} {selected.class}
        </div>
      )}
    </div>
  );
}
