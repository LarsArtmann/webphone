// i18n (de/en). Static strings carry data-i18n attributes applied by
// applyI18n(); dynamic strings (status pill, call cards, errors) go
// through t().
//
// The event log stays English on purpose — it is operator-facing
// diagnostics and the runbook greps these phrasings.

const LANG_KEY = "pbx-lang";

// The message tables are a heterogeneous bag: plain strings and
// formatter functions (the call site writes t("key")(arg)). defineMessages
// is an identity function that exists only to give the literal a contextual
// signature — that is what types the formatter parameters (no implicit any)
// while KEEPING the key union, which an index-signature annotation would
// flatten to string.
/**
 * @template {Record<string, string | ((...args: any[]) => string)>} T
 * @param {T} table
 * @returns {T}
 */
const defineMessages = (table) => table;

/** One dictionary entry: a finished string or the formatter that builds it. */
/** @typedef {string | ((...args: any[]) => string)} IslandMessage */
/** The two shipped languages. */
/** @typedef {"en" | "de"} IslandLang */
/** Every key the tables carry (derived from `en`, never hand-listed). */
/** @typedef {keyof typeof I18N.en} IslandI18nKey */

// Exported for the node:test suite (island-tests/): the en/de parity test
// enumerates keys exactly like the Go-side i18n sync test does.
export const I18N = {
  en: defineMessages({
    regState: "Registration state",
    signedInAs: "signed in as",
    signOut: "sign out",
    signOutTitle: "Unregister and sign out",
    logoutLiveCall: "a call is live — click again to sign out and hang up",
    dialPlaceholder: "Number",
    dialDestLabel: "Number to call",
    dialBackspace: "Delete last digit",
    langLabel: "Language",
    call: "Call",
    hold: "Hold",
    resume: "Resume",
    focus: "Focus",
    mute: "Mute",
    unmute: "Unmute",
    mutedAnnounce: "microphone muted",
    unmutedAnnounce: "microphone live",
    heldAnnounce: "call on hold",
    resumedAnnounce: "call resumed",
    end: "End call",
    incoming: "Incoming call from",
    accept: "Accept",
    reject: "Reject",
    recentCalls: "Recent calls",
    eventLog: "Event log",
    advancedSection: "Diagnostics",
    deviceTest: "Test audio devices",
    offline: "offline",
    registered: "registered",
    offlineBanner: "You are offline — calls cannot be made or received.",
    browserOffline: "browser offline",
    regRejected: "registration rejected — check credentials",
    regRebuilding: "rebuilding connection…",
    onHold: "on hold",
    inCall: "in call",
    volume: "Volume",
    dockLabel: "Other calls",
    focusChanged: (target) => `Switched to ${target}`,
    callHolding: "holding…",
    callResuming: "resuming…",
    calling: "calling…",
    ringing: "ringing…",
    callRinging: (target) => `ringing ${target}`,
    callEstablished: (target) => `connected with ${target}`,
    ending: "ending…",
    transfer: "Transfer",
    transferPrompt: "transfer to",
    transferBlind: "Blind",
    transferAttended: "Attended",
    transferring: "transferring…",
    transferEmpty: "enter a destination to transfer to",
    transferFailed: (detail) => `transfer failed: ${detail}`,
    // Names the next step AND the button the operator just pressed: the
    // consult leg has to exist before Attended has anything to merge.
    transferNoPartner: (attended) =>
      `No second call yet. Dial the person to consult, wait for them to pick up, then press “${attended}” on either call to merge the two.`,
    transferComplete: "transfer completed by the network",
    // The blind transfer's second verdict: the network took the transfer,
    // but the leg it created ended abnormally (the CDR's hangup cause).
    transferFollowup: (target, detail) =>
      `The transferred call to ${target} ended early: ${detail}`,
    reconnectPreserved: (n) => `re-registered; ${n} call(s) preserved`,
    contacts: "Contacts",
    contactShared: "shared",
    contactSave: "save",
    contactRemove: "remove",
    contactSaved: (n) => `contact ${n} saved`,
    contactSaveFailed: (detail) =>
      `contact save failed (${detail}); kept locally`,
    contactsMigrated: (n) => `imported ${n} local contact(s) to the server`,
    voicemail: "Voicemail",
    vmRefresh: "Refresh",
    vmEmpty: "no messages",
    vmDelete: "delete",
    vmAuthFailed: "voicemail needs the operator API (not reachable)",
    vmLoadFailed: (detail) => `could not load voicemail: ${detail}`,
    historyLoadFailed: (detail) => `could not load call history: ${detail}`,
    // How a call in the history ended when it did not end normally. The
    // row shows the raw hangup cause beside the duration; one of these
    // sentences is the tooltip over it.
    historyCauseCallRejected: "The other side refused the call.",
    historyCauseNoAnswer: "The other side did not pick up.",
    historyCauseUserBusy: "The other side was on another call.",
    historyCauseOriginatorCancel:
      "The caller hung up before the call connected.",
    historyCauseDestinationOutOfOrder: "The other side's line is out of order.",
    historyCauseNetworkOutOfOrder:
      "The phone network could not complete the call.",
    historyCauseExchangeRoutingError:
      "The phone network could not route the call.",
    historyCauseUnspecified: "The call ended without a stated reason.",
    contactsLoadFailed: (detail) => `could not load contacts: ${detail}`,
    vmNewCount: (n) => `${n} new`,
    connectionQuality: "Connection quality",
    iceNoMedia:
      "no media path yet — if the other side stays silent, TURN (ports 3478/5349 UDP) may be blocked",
    iceRelay:
      "media relays through TURN (expected behind strict NAT; adds a little latency)",
    iceSrflx: "direct path via STUN (router hole-punched)",
    iceHost: "direct local-network path",
    iceLossIn: (pct) =>
      `${pct}% of the last 10 s never arrived here — packets lost on the way in`,
    iceLossOut: (pct) =>
      `${pct}% of the sent voice never reached the other side — packets lost on the way out`,
    iceConcealed: (pct) =>
      `${pct}% of the last 10 s was synthesized to bridge gaps — dropouts are audible`,
    iceRtt: (ms) => `round trip ${ms} ms — the conversation lags`,
    iceCodec: (codec) =>
      `${codec} instead of Opus — phone-line fidelity; the PBX's codec order decides`,
    iceFailed: "connection failed — media blocked between the networks",
    reconnecting: (delay) => `reconnecting in ${delay}s…`,
    enrollVerified: (email) =>
      `Token verified for ${email}. Follow your device to create the passkey.`,
    enrollSuccess: "Passkey created. Go to the main page and sign in with it.",
    enrollFailed: (status) =>
      `Enrollment failed (HTTP ${status}) — the token may be invalid, expired or already used; ask for a new link if this repeats.`,
    enrollDismissed:
      "Passkey creation was cancelled — submit the token again to retry.",
    enrollNetFailed: "Network error — try again.",
    enrollTokenMissing: "Paste the token from your enrollment link first.",
    callFailed: (detail) => `call failed: ${detail}`,
    callEnded: (dur) => `call ended · ${dur}`,
    missedCall: (from) => `missed call from ${from}`,
    incomingCall: (from) => `Incoming call from ${from}`,
    noActiveCall: "no active call",
    notConnected: "not connected — sign in first",
    audioBlocked:
      "browser blocked audio playback — click the page to enable sound",
    dialEmpty: "enter a number to call",
    nothingDialable: "no dialable characters — use digits, letters, +, * or #",
    invalidDest: "invalid destination number",
    holdFailed: (detail) => `hold failed: ${detail}`,
    resumeFailed: (detail) => `resume failed: ${detail}`,
    acceptFailed: (detail) => `could not accept the call: ${detail}`,
    hangupFailed: (detail) => `could not end the call: ${detail}`,
    dtmfFailed: (detail) => `could not send tone: ${detail}`,
    vmDeleteFailed: (detail) => `could not delete message: ${detail}`,
    vmPlayFailed: (detail) => `could not play message: ${detail}`,
    vmReadFailed: (detail) => `could not mark message as read: ${detail}`,
    rateLimited: (seconds) =>
      seconds === null
        ? "Too many requests"
        : `Too many requests — retry in ${seconds}s`,
    lineSwitchLabel: "Line",
    switchBlockedByCall: "End the call before switching lines.",
    switchFailed: (status) => `Could not switch lines (HTTP ${status}).`,
    switchDone: (line) => `Switched to line ${line}.`,
    cooldownNotice: (lastAgo, left) =>
      lastAgo === "now"
        ? `Last call just now — redial paused${left ? ` (${left} left)` : ""}.`
        : `Last call ${lastAgo} ago — redial paused${left ? ` (${left} left)` : ""}.`,
    dialAnyway: "Dial anyway",
    cooldownOverrideFailed: "Could not override the cooldown — try again.",
    cooldownRow: (left) => `cooling down${left ? ` · ${left} left` : ""}`,
    sseDropped:
      "Live tab updates lost — check the connection; calls keep working.",
    sseRestored: "Live tab updates restored.",
    ssePillLive: "Live tab updates: connected",
    ssePillDown: "Live tab updates: not connected",
    ssePillRetry: "Live tab updates: reconnecting…",
    resuming: "resuming session…",
    crmLogFailed: (detail) =>
      `Call not recorded in the CRM (${detail}) — you can log it manually.`,
    typeaheadLabel: "Contact suggestions",
    audioOutput: "Speaker",
    audioDefault: "System default",
    transcribe: "Transcribe",
    transcribeStop: "Stop transcription",
    transcribeBusy: "Transcribing…",
    transcribeEmpty: "No speech detected",
    copyTranscript: "Copy transcript",
    clearTranscript: "Clear",
    transcriptCleared: "Live transcript cleared.",
    copied: "Copied to clipboard.",
    copyFailed: "Could not copy — select the text manually.",
    transcribeUnsupported:
      "Live transcription is not supported in this browser",
    transcribeFailed: (detail) => `transcription failed: ${detail}`,
    transcribeUnavailable:
      "Live transcription keeps failing — the provider may be unreachable.",
    transcribeLag:
      "Live transcription is lagging behind the call — captions may arrive late.",
    transcribeStarted: "Live transcription started",
    transcribeStopped: "Live transcription stopped",
    transcriptDelta: (text) => `Transcript: ${text}`,
    transcriptSavedToHistory: (n) =>
      `Saved to History — ${n} segment${n === 1 ? "" : "s"}.`,
    transcriptSaveFailed: (detail) =>
      `transcript not saved (${detail}) — it stays on the call card only`,
    captionsTitle: "Live transcript",
    captionsLocal: "audio processed on this server",
    captionsRemote: "audio sent to the configured provider",
    ended: "Ended",
    close: "Close",
    // The call surface (2026-12-02 rebuild): the icon keys, the two
    // setup states and the device popover.
    keypad: "Keypad",
    devicesLabel: "Audio devices",
    microphone: "Microphone",
    callDialing: "Calling",
    callProgress: "Ringing",
    directionOut: "Outgoing call",
    directionIn: "Incoming call",
    micAppliesNext:
      "A microphone picked during a call is used from the next call on.",
    summarizeDraft: "Summarize → draft SMS",
    summarizing: "Summarizing…",
    summarizeReady: "Follow-up draft ready in Messages.",
    summarizeDuplicate: "Already drafted — see Messages.",
    summarizeNoTranscript: "No transcript for that call.",
    summarizeFailed: "The AI agent is unreachable right now.",
    summarizeOffline:
      "You are offline — the draft request never left the browser.",
    // How a call that never connected reads to the person who made or
    // took it (postcall.js callOutcome): the card's short state line
    // first, then the reason that says what happened and what to do.
    callStateNoAnswer: "No answer",
    callStateMissed: "Missed call",
    callStateCancelled: "Cancelled",
    callStateFailed: "Call failed",
    callStateBusy: "Busy",
    callStateDeclined: "Declined",
    callRangFor: (dur) => `rang ${dur}`,
    callMissed: "The caller hung up before you answered.",
    callBusy: "Busy — the line is in use. Try again later.",
    callDeclined: "Declined — the call was declined on the other side.",
    callNotFound: "Number not found — check it and try again.",
    callBlocked: "Call not allowed — the phone network blocked it.",
    callUnreachable:
      "Unavailable — the phone network is not answering right now. Try again.",
    callCancelled: "You hung up before the call connected.",
    callNoAnswer:
      "No answer — the phone network did not respond. Check the number and try again.",
    callNoAnswerRing: "No answer — nobody picked up.",
    callAbsent: "No answer — the phone is switched off or out of range.",
    callRejectedRemote:
      "Call rejected by the phone network. Check the number and try again.",
    callNotAcceptable:
      "Couldn't connect — the other side needs an audio format this phone doesn't support.",
    callAuthFailed:
      "Call refused — the phone system did not accept the sign-in. Sign out and sign in again.",
    callFailedCode: (code) => `Call failed — network code ${code}. Try again.`,
    callFailedUnknown: "The call failed before it connected. Try again.",
    // The switch's own record (the CDR's hangup_cause) named the failure
    // (postcall.js); a token without an explanation is said once.
    callFailedBridgeCause: (cause, explanation) =>
      explanation === cause
        ? `The call failed before it connected: the carrier ended it with ${cause}.`
        : `The call failed before it connected: the carrier ended it with ${cause}. ${explanation}`,
    callAgain: "Call again",
    callBack: "Call back",
    summarizeSettled: "Draft in Messages",
    reviewQueued: "Review queued",
    dispositionAsk: "How did this call end?",
    dispositionAnswered: "Answered",
    dispositionVoicemail: "Voicemail",
    dispositionIvr: "IVR",
    dispositionSaved: (label) => `Verdict saved: ${label}`,
    dispositionFailed: "Saving the verdict failed — try again.",
    callNotePlaceholder: "Add a note for this call…",
    callNoteSave: "Save note",
    callNoteSaved: "Note saved",
    callNoteFailed: "Saving the note failed; try again.",
    callNoteFull: "The note list is full; delete another note first.",
    // The autosave status line (2026-11-18): quiet by design — the
    // announce() surface stays for failures, the line carries the rest.
    callNoteSaving: "Saving…",
    callNoteStatusSaved: "Saved",
    callNoteUnsaved: "Not saved",
  }),
  de: defineMessages({
    regState: "Registrierungsstatus",
    enrollVerified: (email) =>
      `Token verifiziert für ${email}. Folgen Sie Ihrem Gerät, um den Passkey zu erstellen.`,
    enrollSuccess:
      "Passkey erstellt. Gehen Sie zur Hauptseite und melden Sie sich damit an.",
    enrollFailed: (status) =>
      `Hinterlegung fehlgeschlagen (HTTP ${status}) — das Token ist möglicherweise ungültig, abgelaufen oder bereits benutzt; fordern Sie im Zweifel einen neuen Link an.`,
    enrollDismissed:
      "Passkey-Erstellung abgebrochen — Token erneut absenden, um es noch einmal zu versuchen.",
    enrollNetFailed: "Netzwerkfehler — erneut versuchen.",
    enrollTokenMissing: "Fügen Sie zuerst das Token aus Ihrem Link ein.",
    signedInAs: "angemeldet als",
    signOut: "abmelden",
    signOutTitle: "Abmelden und Registrierung lösen",
    logoutLiveCall:
      "ein Gespräch läuft — zum Abmelden und Auflegen erneut klicken",
    dialPlaceholder: "Nummer",
    dialDestLabel: "Nummer zum Anrufen",
    dialBackspace: "Letzte Ziffer löschen",
    langLabel: "Sprache",
    call: "Anrufen",
    hold: "Halten",
    resume: "Fortsetzen",
    focus: "Aktivieren",
    mute: "Stumm",
    unmute: "Stumm aufheben",
    mutedAnnounce: "Mikrofon stumm",
    unmutedAnnounce: "Mikrofon offen",
    heldAnnounce: "Gespräch gehalten",
    resumedAnnounce: "Gespräch fortgesetzt",
    end: "Auflegen",
    incoming: "Eingehender Anruf von",
    accept: "Annehmen",
    reject: "Ablehnen",
    recentCalls: "Letzte Anrufe",
    eventLog: "Ereignisprotokoll",
    advancedSection: "Diagnose",
    deviceTest: "Audiogeräte testen",
    offline: "offline",
    registered: "registriert",
    offlineBanner: "Sie sind offline — Anrufe sind nicht möglich.",
    browserOffline: "Browser offline",
    regRejected: "Registrierung abgelehnt — Zugangsdaten prüfen",
    regRebuilding: "Verbindung wird neu aufgebaut…",
    onHold: "gehalten",
    inCall: "im Gespräch",
    volume: "Lautstärke",
    dockLabel: "Weitere Anrufe",
    focusChanged: (target) => `Umgeschaltet auf ${target}`,
    callHolding: "wird gehalten…",
    callResuming: "wird fortgesetzt…",
    calling: "wird gewählt…",
    ringing: "klingelt…",
    callRinging: (target) => `klingelt bei ${target}`,
    callEstablished: (target) => `verbunden mit ${target}`,
    ending: "wird beendet…",
    transfer: "Weiterleiten",
    transferPrompt: "weiterleiten an",
    transferBlind: "sofort",
    transferAttended: "Rückfrage",
    transferring: "wird weitergeleitet…",
    transferEmpty: "geben Sie ein Weiterleitungsziel ein",
    transferFailed: (detail) => `Weiterleitung fehlgeschlagen: ${detail}`,
    transferNoPartner: (attended) =>
      `Noch kein zweiter Anruf. Wählen Sie die Person an, die Sie fragen möchten, warten Sie, bis sie abnimmt, und drücken Sie dann bei einem der beiden Anrufe auf „${attended}“, um beide Anrufe zu verbinden.`,
    transferComplete: "Weiterleitung vom Netz bestätigt",
    transferFollowup: (target, detail) =>
      `Der weitergeleitete Anruf an ${target} endete vorzeitig: ${detail}`,
    reconnectPreserved: (n) => `neu registriert; ${n} Gespräch(e) erhalten`,
    contacts: "Kontakte",
    contactShared: "gemeinsam",
    contactSave: "merken",
    contactRemove: "entfernen",
    contactSaved: (n) => `Kontakt ${n} gespeichert`,
    contactSaveFailed: (detail) =>
      `Kontakt speichern fehlgeschlagen (${detail}); lokal behalten`,
    contactsMigrated: (n) =>
      n === 1
        ? "1 lokalen Kontakt auf den Server übernommen"
        : `${n} lokale Kontakte auf den Server übernommen`,
    voicemail: "Mailbox",
    vmRefresh: "Aktualisieren",
    vmEmpty: "keine Nachrichten",
    vmDelete: "löschen",
    vmAuthFailed: "Mailbox-API nicht erreichbar",
    vmLoadFailed: (detail) => `Mailbox konnte nicht geladen werden: ${detail}`,
    historyLoadFailed: (detail) =>
      `Anruferliste konnte nicht geladen werden: ${detail}`,
    historyCauseCallRejected: "Die Gegenseite hat den Anruf abgelehnt.",
    historyCauseNoAnswer: "Die Gegenseite ist nicht rangegangen.",
    historyCauseUserBusy: "Die Gegenseite führt bereits ein anderes Gespräch.",
    historyCauseOriginatorCancel:
      "Der Anrufer hat aufgelegt, bevor die Verbindung zustande kam.",
    historyCauseDestinationOutOfOrder:
      "Der Anschluss der Gegenseite ist gestört.",
    historyCauseNetworkOutOfOrder:
      "Das Telefonnetz konnte den Anruf nicht abschließen.",
    historyCauseExchangeRoutingError:
      "Das Telefonnetz konnte den Anruf nicht weiterleiten.",
    historyCauseUnspecified: "Der Anruf wurde ohne genannten Grund beendet.",
    contactsLoadFailed: (detail) =>
      `Kontakte konnten nicht geladen werden: ${detail}`,
    vmNewCount: (n) => `${n} neu`,
    connectionQuality: "Verbindungsqualität",
    iceNoMedia:
      "noch kein Medienweg — falls die Gegenseite stumm bleibt, ist vermutlich TURN (UDP 3478/5349) blockiert",
    iceRelay:
      "Medien laufen über TURN (hinter strengem NAT normal; etwas mehr Laufzeit)",
    iceSrflx: "direkter Weg über STUN (Router-Lochbohrung)",
    iceHost: "direkter Weg im lokalen Netz",
    iceLossIn: (pct) =>
      `${pct} % der letzten 10 s kamen nicht an — Pakete auf dem Weg hierher verloren`,
    iceLossOut: (pct) =>
      `${pct} % der gesendeten Stimme kam nicht an — Pakete auf dem Weg zur Gegenseite verloren`,
    iceConcealed: (pct) =>
      `${pct} % der letzten 10 s wurden künstlich überbrückt — Aussetzer sind hörbar`,
    iceRtt: (ms) => `Hin- und Rückweg ${ms} ms — das Gespräch hängt nach`,
    iceCodec: (codec) =>
      `${codec} statt Opus — Klang wie eine Telefonleitung; die Codec-Reihenfolge der Telefonanlage entscheidet`,
    iceFailed:
      "Verbindung fehlgeschlagen — Medien zwischen den Netzen blockiert",
    reconnecting: (delay) => `Neuverbindung in ${delay}s…`,
    callFailed: (detail) => `Anruf fehlgeschlagen: ${detail}`,
    callEnded: (dur) => `Anruf beendet · ${dur}`,
    missedCall: (from) => `verpasster Anruf von ${from}`,
    incomingCall: (from) => `Eingehender Anruf von ${from}`,
    noActiveCall: "kein aktives Gespräch",
    notConnected: "nicht verbunden — bitte zuerst anmelden",
    audioBlocked:
      "Browser hat die Audiowiedergabe blockiert — Seite anklicken, um Ton zu aktivieren",
    dialEmpty: "bitte eine Nummer eingeben",
    nothingDialable:
      "keine wählbaren Zeichen — Ziffern, Buchstaben, +, * oder # verwenden",
    invalidDest: "ungültige Zielnummer",
    holdFailed: (detail) => `Halten fehlgeschlagen: ${detail}`,
    resumeFailed: (detail) => `Fortsetzen fehlgeschlagen: ${detail}`,
    acceptFailed: (detail) => `Anruf konnte nicht angenommen werden: ${detail}`,
    hangupFailed: (detail) => `Anruf konnte nicht beendet werden: ${detail}`,
    dtmfFailed: (detail) => `Ton konnte nicht gesendet werden: ${detail}`,
    vmDeleteFailed: (detail) =>
      `Nachricht konnte nicht gelöscht werden: ${detail}`,
    vmPlayFailed: (detail) =>
      `Nachricht konnte nicht abgespielt werden: ${detail}`,
    vmReadFailed: (detail) =>
      `Nachricht konnte nicht als gelesen markiert werden: ${detail}`,
    rateLimited: (seconds) =>
      seconds === null
        ? "Zu viele Anfragen"
        : `Zu viele Anfragen — erneuter Versuch in ${seconds}s`,
    lineSwitchLabel: "Linie",
    switchBlockedByCall: "Anruf beenden, bevor die Linie gewechselt wird.",
    switchFailed: (status) => `Linien-Wechsel fehlgeschlagen (HTTP ${status}).`,
    switchDone: (line) => `Auf Linie ${line} gewechselt.`,
    cooldownNotice: (lastAgo, left) =>
      lastAgo === "now"
        ? `Letzter Anruf gerade eben — Wiederholen pausiert${left ? ` (noch ${left})` : ""}.`
        : `Letzter Anruf vor ${lastAgo} — Wiederholen pausiert${left ? ` (noch ${left})` : ""}.`,
    dialAnyway: "Trotzdem anrufen",
    cooldownOverrideFailed:
      "Abkühlung konnte nicht umgangen werden — erneut versuchen.",
    cooldownRow: (left) => `Abklingzeit${left ? ` · noch ${left}` : ""}`,
    sseDropped:
      "Live-Aktualisierungen verloren — Verbindung prüfen; Anrufe funktionieren weiter.",
    sseRestored: "Live-Aktualisierungen wiederhergestellt.",
    ssePillLive: "Live-Aktualisierungen: verbunden",
    ssePillDown: "Live-Aktualisierungen: nicht verbunden",
    ssePillRetry: "Live-Aktualisierungen: verbinde neu…",
    resuming: "Sitzung wird fortgesetzt…",
    crmLogFailed: (detail) =>
      `Anruf nicht im CRM erfasst (${detail}) — bitte manuell nachtragen.`,
    typeaheadLabel: "Kontaktvorschläge",
    audioOutput: "Ausgabe",
    audioDefault: "Systemstandard",
    transcribe: "Transkribieren",
    transcribeStop: "Transkription stoppen",
    transcribeBusy: "Transkribiere…",
    transcribeEmpty: "Keine Sprache erkannt",
    copyTranscript: "Transkript kopieren",
    clearTranscript: "Leeren",
    transcriptCleared: "Live-Transkript geleert.",
    copied: "In die Zwischenablage kopiert.",
    copyFailed: "Kopieren fehlgeschlagen — Text manuell auswählen.",
    transcribeUnsupported:
      "Live-Transkription wird in diesem Browser nicht unterstützt",
    transcribeFailed: (detail) => `Transkription fehlgeschlagen: ${detail}`,
    transcribeUnavailable:
      "Live-Transkription schlägt wiederholt fehl — der Anbieter ist womöglich nicht erreichbar.",
    transcribeLag:
      "Live-Transkription hinkt dem Gespräch hinterher — Untertitel kommen verspätet.",
    transcribeStarted: "Live-Transkription gestartet",
    transcribeStopped: "Live-Transkription gestoppt",
    transcriptDelta: (text) => `Transkript: ${text}`,
    transcriptSavedToHistory: (n) =>
      `In der Historie gespeichert — ${n} Segment${n === 1 ? "" : "e"}.`,
    transcriptSaveFailed: (detail) =>
      `Transkript nicht gespeichert (${detail}) — es bleibt nur auf der Anrufkarte`,
    captionsTitle: "Live-Transkript",
    captionsLocal: "Audio wird auf diesem Server verarbeitet",
    captionsRemote: "Audio geht an den konfigurierten Anbieter",
    ended: "Beendet",
    close: "Schließen",
    keypad: "Tastatur",
    devicesLabel: "Audiogeräte",
    microphone: "Mikrofon",
    callDialing: "Wird gewählt",
    callProgress: "Klingelt",
    directionOut: "Ausgehender Anruf",
    directionIn: "Eingehender Anruf",
    micAppliesNext:
      "Ein während eines Anrufs gewähltes Mikrofon gilt ab dem nächsten Anruf.",
    summarizeDraft: "Zusammenfassen → SMS-Entwurf",
    summarizing: "Fasse zusammen…",
    summarizeReady: "Folge-Entwurf in Nachrichten bereit.",
    summarizeDuplicate: "Bereits entworfen — siehe Nachrichten.",
    summarizeNoTranscript: "Keine Mitschrift für diesen Anruf.",
    summarizeFailed: "Der KI-Agent ist gerade nicht erreichbar.",
    summarizeOffline:
      "Sie sind offline — die Entwurfsanfrage hat den Browser nie verlassen.",
    callStateNoAnswer: "Keine Antwort",
    callStateMissed: "Verpasster Anruf",
    callStateCancelled: "Abgebrochen",
    callStateFailed: "Anruf fehlgeschlagen",
    callStateBusy: "Besetzt",
    callStateDeclined: "Abgelehnt",
    callRangFor: (dur) => `klingelte ${dur}`,
    callMissed: "Der Anrufer hat aufgelegt, bevor Sie abgenommen haben.",
    callBusy: "Besetzt — die Leitung ist belegt. Später erneut versuchen.",
    callDeclined: "Abgelehnt — der Anruf wurde auf der Gegenseite abgelehnt.",
    callNotFound: "Nummer nicht gefunden — prüfen und erneut versuchen.",
    callBlocked: "Anruf nicht erlaubt — das Telefonnetz hat ihn gesperrt.",
    callUnreachable:
      "Nicht erreichbar — das Telefonnetz antwortet gerade nicht. Erneut versuchen.",
    callCancelled: "Sie haben aufgelegt, bevor die Verbindung zustande kam.",
    callNoAnswer:
      "Keine Antwort — das Telefonnetz hat nicht reagiert. Nummer prüfen und erneut versuchen.",
    callNoAnswerRing: "Keine Antwort — es ist niemand rangegangen.",
    callAbsent:
      "Keine Antwort — das Telefon ist ausgeschaltet oder hat keinen Empfang.",
    callRejectedRemote:
      "Anruf vom Telefonnetz abgelehnt — Nummer prüfen und erneut versuchen.",
    callNotAcceptable:
      "Keine Verbindung — die Gegenseite braucht ein Audioformat, das dieses Telefon nicht unterstützt.",
    callAuthFailed:
      "Anruf abgelehnt — die Anmeldung wurde nicht akzeptiert. Ab- und wieder anmelden.",
    callFailedCode: (code) =>
      `Anruf fehlgeschlagen — Netzcode ${code}. Erneut versuchen.`,
    callFailedUnknown:
      "Der Anruf ist vor dem Verbinden fehlgeschlagen. Erneut versuchen.",
    callFailedBridgeCause: (cause, explanation) =>
      explanation === cause
        ? `Der Anruf ist vor dem Verbinden fehlgeschlagen: Der Netzbetreiber hat ihn mit ${cause} beendet.`
        : `Der Anruf ist vor dem Verbinden fehlgeschlagen: Der Netzbetreiber hat ihn mit ${cause} beendet. ${explanation}`,
    callAgain: "Erneut anrufen",
    callBack: "Zurückrufen",
    summarizeSettled: "Entwurf in Nachrichten",
    reviewQueued: "Einschätzung vorgemerkt",
    dispositionAsk: "Wie endete dieses Gespräch?",
    dispositionAnswered: "Angenommen",
    dispositionVoicemail: "Voicemail",
    dispositionIvr: "Automat",
    dispositionSaved: (label) => `Einschätzung gespeichert: ${label}`,
    dispositionFailed:
      "Speichern der Einschätzung fehlgeschlagen — bitte erneut versuchen.",
    callNotePlaceholder: "Notiz zu diesem Gespräch hinzufügen …",
    callNoteSave: "Notiz speichern",
    callNoteSaved: "Notiz gespeichert",
    callNoteFailed:
      "Speichern der Notiz fehlgeschlagen; bitte erneut versuchen.",
    callNoteFull:
      "Die Notizliste ist voll; löschen Sie zuerst eine andere Notiz.",
    callNoteSaving: "Speichern …",
    callNoteStatusSaved: "Gespeichert",
    callNoteUnsaved: "Nicht gespeichert",
  }),
};

// The wp-lang cookie is what the SERVER already renders the shell, tabs
// and <html lang> from (pages.go) — read it FIRST so a cookie≠navigator
// user gets one language everywhere: German tabs under a German phone,
// screen readers announcing with the right phonemes. localStorage only
// leads before the first setLang (which is what writes the cookie).
/** @returns {IslandLang | ""} */
function cookieLang() {
  const match = document.cookie.match(/(?:^|;\s*)wp-lang=(de|en)\b/);
  return match ? /** @type {IslandLang} */ (match[1]) : "";
}

/** @returns {IslandLang | ""} */
function storedLang() {
  try {
    return /** @type {IslandLang} */ (localStorage.getItem(LANG_KEY)) || "";
  } catch {
    // Browser privacy settings that block site data make the
    // localStorage property itself THROW — a module-level throw would
    // kill every translated string. Degrade to the navigator default.
    return "";
  }
}

/** @type {IslandLang} */
let lang =
  cookieLang() ||
  storedLang() ||
  ((navigator.language || "en").toLowerCase().startsWith("de") ? "de" : "en");

// The table value is a finished string OR the formatter for it, and the
// call sites write both t("key") and t("key")(arg). Returning the union
// would force a cast at all 155 call sites for no safety (the KEY is what
// the type gate can check); returning any keeps that split at the seam.
/**
 * @param {IslandI18nKey} key
 * @returns {any}
 */
export function t(key) {
  /** @type {typeof I18N.en} */
  const table = I18N[lang] || I18N.en;
  return table[key] !== undefined ? table[key] : I18N.en[key];
}

/** @returns {IslandLang} */
export function getLang() {
  return lang;
}

/** @param {IslandLang} next */
export function setLang(next) {
  lang = next;
  try {
    localStorage.setItem(LANG_KEY, lang);
  } catch {
    // Blocked site data: the in-memory language still applies for this
    // page life; the persistence is best-effort.
  }
  // Tell the server: tabs and SSE fragments render in the same language
  // (cookie read by every request; no reload — the island never unloads).
  document.cookie = `wp-lang=${lang}; path=/; samesite=strict; max-age=31536000`;
}

export function applyI18n() {
  document.documentElement.lang = lang;
  document.querySelectorAll("[data-i18n]").forEach((node) => {
    const el = /** @type {HTMLElement} */ (node);
    const value = t(/** @type {IslandI18nKey} */ (el.dataset.i18n));
    if (typeof value === "string") el.textContent = value;
  });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((node) => {
    const el = /** @type {HTMLInputElement} */ (node);
    el.placeholder = t(
      /** @type {IslandI18nKey} */ (el.dataset.i18nPlaceholder),
    );
  });
  document.querySelectorAll("[data-i18n-title]").forEach((node) => {
    const el = /** @type {HTMLElement} */ (node);
    el.title = t(/** @type {IslandI18nKey} */ (el.dataset.i18nTitle));
  });
  document.querySelectorAll("[data-i18n-arialabel]").forEach((node) => {
    const el = /** @type {HTMLElement} */ (node);
    el.setAttribute(
      "aria-label",
      t(/** @type {IslandI18nKey} */ (el.dataset.i18nArialabel)),
    );
  });
}
