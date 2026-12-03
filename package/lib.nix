# Shared URL validation for the typed option seams (oauth2.nix, crm.nix):
# the eval-time mirrors of the app's boot-time URL checks. One home, two
# consumers (nix-review split, 2026-10-27).
{ lib }:
let
  self = {
    # A bare absolute https URL with an optional path component — no query
    # string, no fragment (issuer/client URLs are matched or resolved
    # verbatim by the app).
    bareHTTPS = url: lib.match "https://[^/?#]+(/[^?#]*)?" url != null;

    # The app's dialable form (domain.sanitizeDialable): digits, letters,
    # +, * and # survive; every other character is presentation only.
    dialable = lib.stringAsChars (char: if lib.match "[0-9a-zA-Z+*#]" char != null then char else "");

    # The PBX extensions one account owns, whichever key declared them:
    # `extensions` (deprecated) verbatim, `numbers` resolved through the
    # identities map (the extension that presents the number). The mirror
    # of the app's config resolve step, so the typed fronts' password-file
    # assertions see the lines a numbers-declared user really binds.
    lineExtensions =
      identities: user:
      (user.extensions or [ ])
      ++ map (number: self.numberExtension identities number) (user.numbers or [ ]);

    # The one extension presenting a number, or "" when none does (the
    # app refuses the boot in that case; the fronts assert on it).
    numberExtension =
      identities: number:
      let
        wanted = self.dialable number;
        owners = lib.sort lib.lessThan (
          lib.mapAttrsToList (ext: _: ext) (lib.filterAttrs (_: did: self.dialable did == wanted) identities)
        );
      in
      if owners == [ ] then "" else builtins.head owners;

    # The declared numbers no identity presents.
    unresolvedNumbers =
      identities: user:
      lib.filter (number: self.numberExtension identities number == "") (user.numbers or [ ]);
  };
in
self
