import { useEffect, useState, type FormEvent } from "react";
import "./App.css";

const API_URL = "http://localhost:3000";

type Artist = {
  artist_id: number;
  artist_name: string;
  artist_genre: string;
};

export default function App() {
  const [artists, setArtists] = useState<Artist[]>([]);
  const [name, setName] = useState("");
  const [genre, setGenre] = useState("");
  const [error, setError] = useState("");
  const [editingId, setEditingId] = useState<number | null>(null);
  const [editName, setEditName] = useState("");
  const [editGenre, setEditGenre] = useState("");

  async function loadArtists() {
    try {
      const res = await fetch(`${API_URL}/artists`);
      if (!res.ok) throw new Error("Erreur lors du chargement");
      setArtists(await res.json());
      setError("");
    } catch {
      setError("Impossible de joindre l'API");
    }
  }

  useEffect(() => {
    loadArtists();
  }, []);

  async function addArtist(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    try {
      const res = await fetch(`${API_URL}/artists`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ artist_name: name, artist_genre: genre }),
      });
      if (!res.ok) {
        const data = await res.json();
        setError(data.erreur);
        return;
      }
      setName("");
      setGenre("");
      loadArtists();
    } catch {
      setError("Impossible de joindre l'API");
    }
  }

  async function deleteArtist(id: number) {
    try {
      await fetch(`${API_URL}/artists/${id}`, { method: "DELETE" });
      loadArtists();
    } catch {
      setError("Impossible de joindre l'API");
    }
  }

  async function updateArtist(id: number) {
    try{
      const res = await fetch(`${API_URL}/artists/${id}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({artist_name: editName, artist_genre: editGenre }),
      });
      if (!res.ok) {
        const data = await res.json();
        setError(data.erreur);
        return;
      }
      setEditingId(null);
      setError("");
      loadArtists();
    } catch {
      setError("Impossible de joindre l'API")
    }
  }

  function startEdit(a: Artist) {
    setEditingId(a.artist_id);
    setEditName(a.artist_name);
    setEditGenre(a.artist_genre);
  }

  function cancelEdit() {
    setEditingId(null);
  }

 return (
  <div className="app">
    <h1 className="app-title">Artistes</h1>

    {error && <p className="error">{error}</p>}

    <form className="add-form" onSubmit={addArtist}>
      <input
        className="input"
        placeholder="Nom"
        value={name}
        onChange={(e) => setName(e.target.value)}
      />
      <input
        className="input"
        placeholder="Genre"
        value={genre}
        onChange={(e) => setGenre(e.target.value)}
      />
      <button type="submit" className="btn btn-primary">
        Ajouter
      </button>
    </form>

    <ul className="artist-list">
      {artists.map((a) => (
        <li className="artist-item" key={a.artist_id}>
          {editingId === a.artist_id ? (
            <>
              <div className="edit-fields">
                <input
                  className="input"
                  value={editName}
                  onChange={(e) => setEditName(e.target.value)}
                />
                <input
                  className="input"
                  value={editGenre}
                  onChange={(e) => setEditGenre(e.target.value)}
                />
              </div>
              <div className="actions">
                <button
                  className="btn btn-success"
                  onClick={() => updateArtist(a.artist_id)}
                >
                  Enregistrer
                </button>
                <button className="btn btn-ghost" onClick={cancelEdit}>
                  Annuler
                </button>
              </div>
            </>
          ) : (
            <>
              <div className="artist-info">
                <strong className="artist-name">{a.artist_name}</strong>
                <span className="artist-genre">{a.artist_genre}</span>
              </div>
              <div className="actions">
                <button className="btn btn-secondary" onClick={() => startEdit(a)}>
                  Modifier
                </button>
                <button
                  className="btn btn-danger"
                  onClick={() => deleteArtist(a.artist_id)}
                >
                  Supprimer
                </button>
              </div>
            </>
          )}
        </li>
      ))}
    </ul>
  </div>
);
}