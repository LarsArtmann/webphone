// The vendored sip.js surface the island actually uses.
//
// sip.js 0.21.2 ships no types and the pinned bundle is loaded as a
// global (`vendor/sip.min.js`), so this file is the ONE hand-written
// declaration of the CALLS the island makes. It is deliberately narrow:
// a member the island never touches stays undeclared, which is what
// makes a 0.21 → 0.22 upgrade visible as a compile error instead of a
// runtime `undefined is not a function`.
//
// PROVENANCE: read by hand from `internal/web/assets/vendor/sip.min.js`
// (the pinned 0.21.2 bundle, pinned again by `internal/web/assets/assets.go`
// and by `./update.sh`, which re-fetches, re-bundles and swaps the file).
// `update.sh` does NOT re-derive this declaration — a bump means re-reading
// the bundle's public surface against the island's call sites, which is the
// one deliberate manual step in that script.
//
// Scope note: option bags are typed `unknown` on purpose. sip.js's
// option surface is large, versioned with the bundle, and not the
// contract this repo owns; the RETURN shapes and the state machine are.

/** A sip.js URI (SIP.UserAgent.makeURI's result). */
interface SipUri {
  user?: string;
  host?: string;
  toString(): string;
}

/** The literal session-state vocabulary sip.js emits. */
type SipSessionStateName =
  | "Initial"
  | "Establishing"
  | "Established"
  | "Terminating"
  | "Terminated";

/** The literal registerer-state vocabulary sip.js emits. */
type SipRegistererStateName = "Initial" | "Registered" | "Unregistered" | "Terminated";

/** A sip.js state machine subscriber. */
interface SipStateChange<StateName> {
  addListener(listener: (state: StateName) => void): void;
  removeListener(listener: (state: StateName) => void): void;
}

/** The description handler sip.js builds around one peer connection. */
interface SipSessionDescriptionHandler {
  peerConnection: RTCPeerConnection;
  /** 0.21 media-hold helpers; optional because a custom handler may omit them. */
  enableReceiverTracks?(enabled: boolean): void;
  enableSenderTracks?(enabled: boolean): void;
}

/** One in-dialog NOTIFY (the REFER verdict rides this). */
interface SipNotification {
  /** The raw sipfrag body ("SIP/2.0 200 OK\r\n…"); absent on a bare notify. */
  request?: { body?: string };
  accept(): Promise<void>;
}

/** A live SIP dialog (inviter or invitation). */
interface SipSession {
  readonly id: string;
  readonly state: SipSessionStateName;
  readonly stateChange: SipStateChange<SipSessionStateName>;
  readonly sessionDescriptionHandler: SipSessionDescriptionHandler | null;
  /** The far end as sip.js parsed the From header: the uri user part and
   * the (unquoted) display name, "" when the From carried none. */
  readonly remoteIdentity:
    | { uri?: { user?: string }; displayName?: string }
    | undefined;
  invite(options?: unknown): Promise<void>;
  accept(options?: unknown): Promise<void>;
  reject(options?: unknown): Promise<void>;
  bye(): Promise<void>;
  hold(options?: unknown): Promise<void>;
  unhold(options?: unknown): Promise<void>;
  mute(options?: unknown): void;
  unmute(options?: unknown): void;
  /** INFO with a body — the DTMF relay and mid-call signalling path. */
  info(options?: unknown): Promise<void>;
  /** REFER: a SipUri for a blind transfer, the partner SipSession for
   * attended (the network bridges via Replaces). */
  refer(
    target: SipSession | SipUri,
    options?: { onNotify?: (notification: SipNotification) => void },
  ): Promise<void>;
}

/** An outbound dialog. */
interface SipInviter extends SipSession {
  /** Aborts an INVITE that has no final answer yet. */
  cancel(): Promise<void>;
}

/** An inbound dialog. */
interface SipInvitation extends SipSession {
  /** The received INVITE. getHeader answers the first value of a header,
   * "" when the request carries none (connection.js reads the carrier
   * identity headers Remote-Party-ID / P-Asserted-Identity off it). */
  readonly request: { getHeader(name: string): string };
}

/** One registration transport. */
interface SipRegisterer {
  readonly state: SipRegistererStateName;
  readonly stateChange: SipStateChange<SipRegistererStateName>;
  register(options?: unknown): Promise<void>;
  unregister(options?: unknown): Promise<void>;
  dispose(): Promise<void>;
}

/** The user agent's one registration transport. */
interface SipTransport {
  disconnect(): Promise<void>;
}

/** The user agent (one per connection). */
interface SipUserAgent {
  start(): Promise<void>;
  stop(): Promise<void>;
  reconnect(): Promise<void>;
  isConnected(): boolean;
  /** Public on the 0.21 UserAgent; force-closed when a hung stop leaves it open. */
  readonly transport: SipTransport;
}

/** A description-handler factory as sip.js invokes it. */
type SipDescriptionHandlerFactory = (
  session: SipSession,
  options: unknown,
) => SipSessionDescriptionHandler;

/** One sip.js SDP modifier. sip.js runs a dialog's modifiers on the local
 * offer/answer AND on the remote one (0.21.2 `applyModifiers`), so a
 * modifier can never tell which side of the call it is looking at. */
type SipDescriptionHandlerModifier = (
  description: RTCSessionDescriptionInit,
) => Promise<RTCSessionDescriptionInit>;

/** The media ask every new dialog carries (calls.js sessionMediaOptions). */
interface SipSessionMediaOptions {
  sessionDescriptionHandlerOptions: {
    constraints: { audio: boolean; video: boolean };
  };
  sessionDescriptionHandlerModifiers: SipDescriptionHandlerModifier[];
}

declare const SIP: {
  UserAgent: {
    new (options?: unknown): SipUserAgent;
    makeURI(uri: string): SipUri | undefined;
  };
  Inviter: new (userAgent: SipUserAgent, target: string | SipUri, options?: unknown) => SipInviter;
  Registerer: new (userAgent: SipUserAgent, options?: unknown) => SipRegisterer;
  SessionState: {
    Initial: "Initial";
    Establishing: "Establishing";
    Established: "Established";
    Terminating: "Terminating";
    Terminated: "Terminated";
  };
  RegistererState: {
    Initial: "Initial";
    Registered: "Registered";
    Unregistered: "Unregistered";
    Terminated: "Terminated";
  };
  Web: {
    defaultSessionDescriptionHandlerFactory(
      mediaStreamFactory?: unknown,
    ): SipDescriptionHandlerFactory;
  };
};
