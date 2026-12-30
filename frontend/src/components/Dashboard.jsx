import { useEffect, useState } from "react";
import {
  LogOut,
  Plus,
  Users,
  Calendar,
  Search,
  BookOpen,
  Check,
  X,
  Inbox,
} from "lucide-react";
import { apiRequest } from "../api";

export default function Dashboard({ onLogout }) {
  const [sessions, setSessions] = useState([]);
  const [myRequests, setMyRequests] = useState([]);
  const [activeTab, setActiveTab] = useState("sessions"); // "sessions" | "requests"
  const [showCreate, setShowCreate] = useState(false);

  // Cererile unei sesiuni (pentru creator / admin)
  const [selectedSessionId, setSelectedSessionId] = useState(null);
  const [sessionRequests, setSessionRequests] = useState([]);
  const [loadingRequests, setLoadingRequests] = useState(false);

  // Filtre
  const [subjectFilter, setSubjectFilter] = useState("");
  const [levelFilter, setLevelFilter] = useState("");
  const [modeFilter, setModeFilter] = useState("");

  // Mesaje feedback
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  // Formular sesiune nouă
  const [form, setForm] = useState({
    title: "",
    subject: "",
    description: "",
    start_time: "2027-02-01T18:00:00Z",
    end_time: "2027-02-01T20:00:00Z",
    max_participants: 4,
    level: "beginner",
    mode: "online",
  });

  async function loadSessions() {
    try {
      const params = new URLSearchParams();
      if (subjectFilter) params.append("subject", subjectFilter);
      if (levelFilter) params.append("level", levelFilter);
      if (modeFilter) params.append("mode", modeFilter);
      params.append("page", "1");
      params.append("limit", "20");

      const res = await apiRequest(`/sessions?${params.toString()}`);
      setSessions(res.data || []);
    } catch (err) {
      setError(err.message);
    }
  }

  async function loadMyRequests() {
    try {
      const res = await apiRequest("/requests/me");
      setMyRequests(res.data || []);
    } catch (err) {
      setError(err.message);
    }
  }

  useEffect(() => {
    loadSessions();
    loadMyRequests();
  }, []);

  async function handleCreateSession(e) {
    e.preventDefault();
    setError("");
    setMessage("");

    try {
      await apiRequest("/sessions", {
        method: "POST",
        body: JSON.stringify({
          ...form,
          max_participants: Number(form.max_participants),
        }),
      });
      setMessage("Sesiune creată cu succes!");
      setShowCreate(false);
      loadSessions();
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleJoin(sessionId) {
    setError("");
    setMessage("");

    try {
      await apiRequest(`/sessions/${sessionId}/join`, { method: "POST" });
      setMessage("Cerere de participare trimisă!");
      loadMyRequests();
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleToggleSessionRequests(sessionId) {
    setError("");
    setMessage("");

    if (selectedSessionId === sessionId) {
      setSelectedSessionId(null);
      setSessionRequests([]);
      return;
    }

    setLoadingRequests(true);
    try {
      const res = await apiRequest(`/sessions/${sessionId}/requests`);
      setSessionRequests(res.data || []);
      setSelectedSessionId(sessionId);
    } catch (err) {
      setSelectedSessionId(null);
      setSessionRequests([]);
      setError(err.message);
    } finally {
      setLoadingRequests(false);
    }
  }

  async function handleRespond(requestId, action) {
    setError("");
    setMessage("");

    try {
      await apiRequest(`/requests/${requestId}`, {
        method: "PUT",
        body: JSON.stringify({ action }),
      });
      setMessage(
        action === "accept"
          ? "Cerere acceptată cu succes!"
          : "Cerere respinsă."
      );
      if (selectedSessionId) {
        const res = await apiRequest(`/sessions/${selectedSessionId}/requests`);
        setSessionRequests(res.data || []);
      }
      loadMyRequests();
    } catch (err) {
      setError(err.message);
    }
  }

  const statusBadge = {
    pending: "bg-amber-100 text-amber-800",
    accepted: "bg-emerald-100 text-emerald-800",
    rejected: "bg-red-100 text-red-800",
  };

  return (
    <div className="min-h-screen bg-slate-50">
      {/* Header */}
      <header className="bg-white border-b border-slate-200 sticky top-0 z-10">
        <div className="max-w-5xl mx-auto px-4 h-16 flex items-center justify-between">
          <div className="flex items-center gap-2 text-indigo-600">
            <BookOpen className="w-6 h-6" />
            <span className="font-bold text-lg text-slate-900">StudyBuddy</span>
          </div>

          <div className="flex items-center gap-3">
            <button
              onClick={() => setShowCreate(!showCreate)}
              className="flex items-center gap-1.5 bg-indigo-600 hover:bg-indigo-700 text-white text-sm font-medium px-3.5 py-2 rounded-lg transition cursor-pointer"
            >
              <Plus className="w-4 h-4" />
              Sesiune nouă
            </button>
            <button
              onClick={onLogout}
              className="flex items-center gap-1.5 text-slate-600 hover:text-slate-900 text-sm px-3 py-2 rounded-lg hover:bg-slate-100 transition cursor-pointer"
            >
              <LogOut className="w-4 h-4" />
              Ieșire
            </button>
          </div>
        </div>
      </header>

      <main className="max-w-5xl mx-auto px-4 py-8">
        {/* Feedback messages */}
        {message && (
          <div className="mb-4 p-3 rounded-lg bg-emerald-50 text-emerald-800 text-sm border border-emerald-200">
            {message}
          </div>
        )}
        {error && (
          <div className="mb-4 p-3 rounded-lg bg-red-50 text-red-700 text-sm border border-red-200">
            {error}
          </div>
        )}

        {/* Formular creare sesiune */}
        {showCreate && (
          <form
            onSubmit={handleCreateSession}
            className="mb-8 bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-4"
          >
            <h2 className="text-lg font-semibold text-slate-900">
              Creează o sesiune de studiu
            </h2>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <input
                required
                placeholder="Titlu (ex: Recenzie structuri de date)"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
              />
              <input
                required
                placeholder="Materie (ex: Golang)"
                value={form.subject}
                onChange={(e) => setForm({ ...form, subject: e.target.value })}
                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
              />
              <input
                placeholder="Descriere scurtă"
                value={form.description}
                onChange={(e) =>
                  setForm({ ...form, description: e.target.value })
                }
                className="rounded-lg border border-slate-300 px-3 py-2 text-sm md:col-span-2"
              />
              <select
                value={form.level}
                onChange={(e) => setForm({ ...form, level: e.target.value })}
                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
              >
                <option value="beginner">Beginner</option>
                <option value="intermediate">Intermediate</option>
                <option value="advanced">Advanced</option>
              </select>
              <select
                value={form.mode}
                onChange={(e) => setForm({ ...form, mode: e.target.value })}
                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
              >
                <option value="online">Online</option>
                <option value="offline">Offline</option>
              </select>
              <input
                type="number"
                min={1}
                value={form.max_participants}
                onChange={(e) =>
                  setForm({ ...form, max_participants: e.target.value })
                }
                className="rounded-lg border border-slate-300 px-3 py-2 text-sm"
                placeholder="Nr. max participanți"
              />
            </div>
            <div className="flex gap-2">
              <button
                type="submit"
                className="bg-indigo-600 hover:bg-indigo-700 text-white text-sm font-medium px-4 py-2 rounded-lg cursor-pointer"
              >
                Salvează sesiunea
              </button>
              <button
                type="button"
                onClick={() => setShowCreate(false)}
                className="bg-slate-100 hover:bg-slate-200 text-slate-700 text-sm font-medium px-4 py-2 rounded-lg cursor-pointer"
              >
                Anulează
              </button>
            </div>
          </form>
        )}

        {/* Tabs */}
        <div className="flex gap-2 mb-6 border-b border-slate-200">
          <button
            onClick={() => setActiveTab("sessions")}
            className={`px-4 py-2.5 text-sm font-medium border-b-2 transition cursor-pointer ${
              activeTab === "sessions"
                ? "border-indigo-600 text-indigo-600"
                : "border-transparent text-slate-500 hover:text-slate-700"
            }`}
          >
            Sesiuni ({sessions.length})
          </button>
          <button
            onClick={() => setActiveTab("requests")}
            className={`px-4 py-2.5 text-sm font-medium border-b-2 transition cursor-pointer ${
              activeTab === "requests"
                ? "border-indigo-600 text-indigo-600"
                : "border-transparent text-slate-500 hover:text-slate-700"
            }`}
          >
            Cererile mele ({myRequests.length})
          </button>
        </div>

        {/* Tab: Sesiuni */}
        {activeTab === "sessions" && (
          <>
            <div className="flex flex-wrap gap-3 mb-6">
              <div className="relative flex-1 min-w-[200px]">
                <Search className="w-4 h-4 text-slate-400 absolute left-3 top-2.5" />
                <input
                  placeholder="Caută după materie..."
                  value={subjectFilter}
                  onChange={(e) => setSubjectFilter(e.target.value)}
                  className="w-full pl-9 pr-3 py-2 rounded-lg border border-slate-300 bg-white text-sm"
                />
              </div>
              <select
                value={levelFilter}
                onChange={(e) => setLevelFilter(e.target.value)}
                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
              >
                <option value="">Toate nivelurile</option>
                <option value="beginner">Beginner</option>
                <option value="intermediate">Intermediate</option>
                <option value="advanced">Advanced</option>
              </select>
              <select
                value={modeFilter}
                onChange={(e) => setModeFilter(e.target.value)}
                className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
              >
                <option value="">Toate modurile</option>
                <option value="online">Online</option>
                <option value="offline">Offline</option>
              </select>
              <button
                onClick={loadSessions}
                className="bg-slate-900 hover:bg-slate-800 text-white text-sm font-medium px-4 py-2 rounded-lg cursor-pointer"
              >
                Filtrează
              </button>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {sessions.map((s) => (
                <div
                  key={s.id}
                  className="bg-white rounded-2xl border border-slate-200 p-5 shadow-sm flex flex-col justify-between"
                >
                  <div>
                    <div className="flex items-start justify-between gap-2 mb-2">
                      <span className="text-xs font-semibold uppercase tracking-wide text-indigo-600 bg-indigo-50 px-2.5 py-1 rounded-full">
                        {s.subject}
                      </span>
                      <span className="text-xs text-slate-500 capitalize">
                        {s.level} · {s.mode}
                      </span>
                    </div>
                    <h3 className="text-lg font-semibold text-slate-900 mb-1">
                      {s.title}
                    </h3>
                    <p className="text-sm text-slate-600 mb-4">
                      {s.description || "Fără descriere."}
                    </p>
                  </div>

                  <div>
                    <div className="flex items-center justify-between gap-2 pt-3 border-t border-slate-100">
                      <div className="flex items-center gap-3 text-xs text-slate-500">
                        <span className="flex items-center gap-1">
                          <Users className="w-3.5 h-3.5" />
                          Max {s.max_participants}
                        </span>
                        <span className="flex items-center gap-1">
                          <Calendar className="w-3.5 h-3.5" />
                          {new Date(s.start_time).toLocaleDateString("ro-RO")}
                        </span>
                      </div>
                      <div className="flex items-center gap-2">
                        <button
                          onClick={() => handleToggleSessionRequests(s.id)}
                          className="flex items-center gap-1 text-xs font-medium bg-slate-100 hover:bg-slate-200 text-slate-700 px-2.5 py-1.5 rounded-lg transition cursor-pointer"
                        >
                          <Inbox className="w-3.5 h-3.5" />
                          {selectedSessionId === s.id
                            ? "Ascunde"
                            : "Vezi cereri"}
                        </button>
                        <button
                          onClick={() => handleJoin(s.id)}
                          className="text-xs font-medium bg-indigo-600 hover:bg-indigo-700 text-white px-3 py-1.5 rounded-lg transition cursor-pointer"
                        >
                          Cere să participi
                        </button>
                      </div>
                    </div>

                    {/* Lista de cereri pentru această sesiune */}
                    {selectedSessionId === s.id && (
                      <div className="mt-4 pt-3 border-t border-slate-100 space-y-2">
                        <p className="text-xs font-semibold text-slate-700">
                          Cereri primite ({sessionRequests.length})
                        </p>
                        {loadingRequests && (
                          <p className="text-xs text-slate-500">
                            Se încarcă...
                          </p>
                        )}
                        {!loadingRequests && sessionRequests.length === 0 && (
                          <p className="text-xs text-slate-500">
                            Nu există cereri pentru această sesiune.
                          </p>
                        )}
                        {sessionRequests.map((req) => (
                          <div
                            key={req.id}
                            className="flex items-center justify-between gap-2 bg-slate-50 rounded-lg p-2.5 border border-slate-200"
                          >
                            <div className="min-w-0">
                              <p className="text-xs font-medium text-slate-900 truncate">
                                {req.user?.name || `User #${req.user_id}`}
                              </p>
                              <p className="text-[11px] text-slate-500 truncate">
                                {req.user?.email || ""}
                              </p>
                            </div>

                            <div className="flex items-center gap-1.5 shrink-0">
                              <span
                                className={`text-[11px] font-semibold px-2 py-0.5 rounded-full capitalize ${
                                  statusBadge[req.status] ||
                                  "bg-slate-100 text-slate-700"
                                }`}
                              >
                                {req.status}
                              </span>
                              {req.status === "pending" && (
                                <>
                                  <button
                                    onClick={() =>
                                      handleRespond(req.id, "accept")
                                    }
                                    title="Acceptă"
                                    className="p-1.5 rounded-md bg-emerald-600 hover:bg-emerald-700 text-white transition cursor-pointer"
                                  >
                                    <Check className="w-3.5 h-3.5" />
                                  </button>
                                  <button
                                    onClick={() =>
                                      handleRespond(req.id, "reject")
                                    }
                                    title="Respinge"
                                    className="p-1.5 rounded-md bg-red-600 hover:bg-red-700 text-white transition cursor-pointer"
                                  >
                                    <X className="w-3.5 h-3.5" />
                                  </button>
                                </>
                              )}
                            </div>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                </div>
              ))}
            </div>

            {sessions.length === 0 && (
              <p className="text-center text-slate-500 py-12 text-sm">
                Nu există sesiuni care să corespundă filtrelor.
              </p>
            )}
          </>
        )}

        {/* Tab: Cererile mele */}
        {activeTab === "requests" && (
          <div className="space-y-3">
            {myRequests.map((req) => (
              <div
                key={req.id}
                className="bg-white rounded-xl border border-slate-200 p-4 flex items-center justify-between"
              >
                <div>
                  <p className="font-medium text-slate-900">
                    {req.session?.title || `Sesiunea #${req.session_id}`}
                  </p>
                  <p className="text-xs text-slate-500">
                    {req.session?.subject || "—"}
                  </p>
                </div>
                <span
                  className={`text-xs font-semibold px-2.5 py-1 rounded-full capitalize ${
                    statusBadge[req.status] || "bg-slate-100 text-slate-700"
                  }`}
                >
                  {req.status}
                </span>
              </div>
            ))}
            {myRequests.length === 0 && (
              <p className="text-center text-slate-500 py-12 text-sm">
                Nu ai trimis încă nicio cerere de participare.
              </p>
            )}
          </div>
        )}
      </main>
    </div>
  );
}
