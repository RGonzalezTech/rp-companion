import {useState, useEffect, useRef, useCallback} from "react";
import {AppService, type CharacterDTO} from "../../lib/api-adapter";

interface Props {
  selectedCharacterId: number | null;
  onChange: (character: CharacterDTO | null) => void;
  onManageCharacters: () => void;
  onEditCharacter: (character: CharacterDTO) => void;
  refreshKey?: number;
}

const CLASS_COLORS: Record<string, string> = {
  paladin: "#F48CBA",
  druid: "#FF7C0A",
  warrior: "#C69B6D",
  mage: "#3FC7EB",
  priest: "#FFFFFF",
  warlock: "#8788EE",
  rogue: "#FFF468",
  hunter: "#AAD372",
  shaman: "#0070DD",
  "death knight": "#C41E3A",
  monk: "#00FF98",
  "demon hunter": "#A330C9",
  evoker: "#33937F",
};

function getMonogram(name: string): string {
  if (!name || !name.trim()) return "?";
  const words = name.trim().split(/\s+/);
  if (words.length >= 2) {
    return (words[0][0] + words[1][0]).toUpperCase();
  }
  return name.slice(0, 2).toUpperCase();
}

function getClassColor(className: string): string {
  const key = className.toLowerCase().trim();
  return CLASS_COLORS[key] || "#ffd100";
}

export default function CharacterSelect({
  selectedCharacterId,
  onChange,
  onManageCharacters,
  onEditCharacter,
  refreshKey = 0,
}: Props) {
  const [characters, setCharacters] = useState<CharacterDTO[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [retryKey, setRetryKey] = useState(0);
  const [isOpen, setIsOpen] = useState(false);
  const isFirstLoad = useRef(true);
  const dropdownRef = useRef<HTMLDivElement>(null);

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

  // Close dropdown on outside click
  useEffect(() => {
    if (!isOpen) return;
    const handler = (e: MouseEvent) => {
      if (dropdownRef.current && !dropdownRef.current.contains(e.target as Node)) {
        setIsOpen(false);
      }
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, [isOpen]);

  const handleRetry = useCallback(() => {
    setRetryKey((k) => k + 1);
  }, []);

  const handleSelect = useCallback(
    (char: CharacterDTO) => {
      onChange(char);
      setIsOpen(false);
    },
    [onChange],
  );

  const handleNewCharacter = useCallback(() => {
    onManageCharacters();
    setIsOpen(false);
  }, [onManageCharacters]);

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
  const classColor = selected ? getClassColor(selected.class) : "#ffd100";
  const monogram = selected ? getMonogram(selected.name) : "?";

  return (
    <div className="character-select" ref={dropdownRef} style={{position: "relative"}}>
      <div
        className="character-bar-content"
        style={{
          display: "flex",
          alignItems: "center",
          gap: "10px",
        }}
      >
        {/* Dropdown trigger button */}
        <button
          type="button"
          className="character-select-trigger"
          onClick={() => setIsOpen(!isOpen)}
          aria-haspopup="listbox"
          aria-expanded={isOpen}
          style={{
            display: "flex",
            alignItems: "center",
            gap: "10px",
            flex: 1,
            background: "rgba(10, 12, 17, 0.55)",
            border: "1px solid #353947",
            borderRadius: "6px",
            padding: "4px 10px 4px 6px",
            cursor: "pointer",
            fontFamily: "inherit",
            textAlign: "left",
            color: "inherit",
            minWidth: 0,
          }}
        >
          {/* Portrait medallion */}
          <div
            className="wow-portrait-ring"
            style={{
              width: "36px",
              height: "36px",
              borderRadius: "50%",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              fontSize: "13px",
              fontWeight: 700,
              color: classColor,
              flexShrink: 0,
            }}
          >
            {monogram}
          </div>

          {/* Character info or placeholder */}
          <div style={{minWidth: 0}}>
            {selected ? (
              <>
                <div className="section-label">{selected.name}</div>
                <div className="section-sub">
                  {selected.race} {selected.class}
                </div>
              </>
            ) : (
              <div className="section-label">Select a character</div>
            )}
          </div>

          {/* Dropdown arrow */}
          <span
            style={{
              marginLeft: "auto",
              fontSize: "8px",
              color: "#8d92a3",
              flexShrink: 0,
            }}
          >
            ▼
          </span>
        </button>

        {/* Contextual Edit/New button */}
        <button
          type="button"
          className="btn-gold"
          onClick={() => {
            if (selected) {
              onEditCharacter(selected);
            } else {
              onManageCharacters();
            }
          }}
        >
          {selected ? "Edit" : "New"}
        </button>
      </div>

      {/* Dropdown menu */}
      {isOpen && (
        <div
          className="character-dropdown"
          role="listbox"
          onKeyDown={(e) => {
            if (e.key === "Escape") {
              setIsOpen(false);
              e.preventDefault();
            }
            if (e.key === "Enter") {
              const focused = document.activeElement;
              if (focused && focused.getAttribute("role") === "option") {
                (focused as HTMLElement).click();
              }
              e.preventDefault();
            }
          }}
          style={{
            position: "absolute",
            top: "100%",
            left: 0,
            right: 0,
            zIndex: 100,
            background: "#151722",
            border: "1px solid #323240",
            borderRadius: "4px",
            boxShadow: "0 4px 16px rgba(0,0,0,0.6)",
            maxHeight: "240px",
            overflowY: "auto",
            marginTop: "2px",
          }}
        >
          {characters.map((c) => {
            const isSelected = c.id === selectedCharacterId;
            const charColor = getClassColor(c.class);
            return (
              <button
                key={c.id}
                type="button"
                role="option"
                aria-selected={isSelected}
                className="character-option"
                onClick={() => handleSelect(c)}
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: "8px",
                  width: "100%",
                  padding: "8px 12px",
                  background: isSelected
                    ? "rgba(255,209,0,0.08)"
                    : "transparent",
                  border: "none",
                  cursor: "pointer",
                  fontFamily: "inherit",
                  fontSize: "13px",
                  color: "#d0d0d0",
                  textAlign: "left",
                }}
              >
                {/* Class color dot */}
                <span
                  style={{
                    width: "8px",
                    height: "8px",
                    borderRadius: "50%",
                    backgroundColor: charColor,
                    display: "inline-block",
                    flexShrink: 0,
                  }}
                />

                {/* Character name */}
                <span
                  style={{
                    color: charColor,
                    fontWeight: 600,
                  }}
                >
                  {c.name}
                </span>

                {/* Race / Class */}
                <span
                  style={{
                    marginLeft: "auto",
                    color: "#8d92a3",
                    fontSize: "11px",
                    flexShrink: 0,
                  }}
                >
                  {c.race} {c.class}
                </span>

                {/* Active badge */}
                {isSelected && (
                  <span
                    style={{
                      fontSize: "10px",
                      color: "#ffd100",
                      background: "rgba(255,209,0,0.12)",
                      padding: "1px 6px",
                      borderRadius: "3px",
                      fontWeight: 600,
                      flexShrink: 0,
                    }}
                  >
                    Active
                  </span>
                )}

                {/* Edit button — span to avoid nesting button inside button */}
                <span
                  role="button"
                  tabIndex={0}
                  aria-label={`Edit ${c.name}`}
                  onClick={(e) => {
                    e.stopPropagation();
                    onEditCharacter(c);
                    setIsOpen(false);
                  }}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      e.stopPropagation();
                      onEditCharacter(c);
                      setIsOpen(false);
                    }
                  }}
                  style={{
                    background: "none",
                    border: "none",
                    cursor: "pointer",
                    fontSize: "12px",
                    padding: "2px 4px",
                    color: "#8d92a3",
                    flexShrink: 0,
                    lineHeight: 1,
                  }}
                  title={`Edit ${c.name}`}
                >
                  ✎
                </span>
              </button>
            );
          })}

          {/* New Character button */}
          <button
            type="button"
            className="character-option new-character"
            onClick={handleNewCharacter}
            style={{
              display: "flex",
              alignItems: "center",
              gap: "8px",
              width: "100%",
              padding: "8px 12px",
              background: "transparent",
              border: "none",
              borderTop: "1px solid #323240",
              cursor: "pointer",
              fontFamily: "inherit",
              fontSize: "13px",
              color: "#ffd100",
              textAlign: "left",
            }}
          >
            + New Character…
          </button>
        </div>
      )}
    </div>
  );
}
