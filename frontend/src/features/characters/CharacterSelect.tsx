import {useState, useEffect, useRef, useCallback} from "react";
import {AppService, type CharacterDTO} from "../../lib/api-adapter";

interface Props {
  selectedCharacterId: number | null;
  onChange: (character: CharacterDTO | null) => void;
  onManageCharacters: () => void;
  refreshKey?: number;
}

export default function CharacterSelect({
  selectedCharacterId,
  onChange,
  onManageCharacters,
  refreshKey = 0,
}: Props) {
  const [characters, setCharacters] = useState<CharacterDTO[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [retryKey, setRetryKey] = useState(0);
  const isFirstLoad = useRef(true);

  useEffect(() => {
    let cancelled = false;
    setError(null);
    if (isFirstLoad.current) {
      setLoading(true);
    }

    AppService.GetCharacters()
      .then((chars) => {
        if (cancelled) return;
        setCharacters(chars ?? []);
        setLoading(false);
        isFirstLoad.current = false;
      })
      .catch((e: unknown) => {
        if (cancelled) return;
        setLoading(false);
        isFirstLoad.current = false;
        setError(e instanceof Error ? e.message : "Failed to load characters");
      });

    return () => {
      cancelled = true;
    };
  }, [refreshKey, retryKey]);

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

  const handleRetry = useCallback(() => {
    setRetryKey((k) => k + 1);
  }, []);

  if (loading) {
    return <div className="loading-state">Loading characters…</div>;
  }

  if (error) {
    return (
      <div className="character-select error-state">
        <p>Failed to load characters</p>
        <button type="button" className="btn" onClick={handleRetry}>
          Retry
        </button>
      </div>
    );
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
