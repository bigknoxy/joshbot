{
  # joshbot — a nanobot-class personal AI agent as a single static Go binary.
  #
  #   nix run github:bigknoxy/joshbot
  #
  # The flake serves the binary from the latest GitHub release, so what nix
  # runs is the same artifact the curl install fetches — no compile, no
  # dependency graph to hash. After a new release, bump `version` and the
  # four hashes below; `nix build` prints the hash it expected on a mismatch,
  # or recompute one directly:
  #
  #   nix hash file --sri joshbot_v<ver>_linux_amd64
  description = "A nanobot-class personal AI agent as a single ~16MB Go binary — no Python, no venv";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        version = "1.73.0";
        assets = {
          x86_64-linux = { asset = "joshbot_v${version}_linux_amd64"; hash = "sha256-qNq+aK4bCbzR/O1xncGS66Mw8ZeqAjE0pQEIXPxyvJo="; };
          aarch64-linux = { asset = "joshbot_v${version}_linux_arm64"; hash = "sha256-Cp8PRhZt8cMCfmdPMVgm0S2lw7x7baoycZ3xki2unvY="; };
          x86_64-darwin = { asset = "joshbot_v${version}_darwin_amd64"; hash = "sha256-WbMakyrp6sjIUellrTgLuv2Sdzjwpj0sWzpzXHEH1xE="; };
          aarch64-darwin = { asset = "joshbot_v${version}_darwin_arm64"; hash = "sha256-IC55X6thdgB418KWvpGJnuTq8e2zNlQ2nMBqXFgcnok="; };
        };
      in
      rec {
        packages.default = packages.joshbot;
        packages.joshbot = pkgs.stdenv.mkDerivation {
          pname = "joshbot";
          inherit version;
          src = pkgs.fetchurl {
            url = "https://github.com/bigknoxy/joshbot/releases/download/v${version}/${assets.${system}.asset}";
            hash = assets.${system}.hash;
          };
          dontUnpack = true;
          dontConfigure = true;
          dontBuild = true;
          installPhase = ''
            runHook preInstall
            install -Dm755 $src $out/bin/joshbot
            runHook postInstall
          '';
          meta = with pkgs.lib; {
            description = "Nanobot-class personal AI agent as a single static Go binary";
            longDescription = ''
              A nanobot-class personal AI agent in one ~16MB static Go binary —
              no Python, no venv, no runtime dependencies. Self-hosted, curl to
              running, scriptable enough to test in CI.
            '';
            homepage = "https://github.com/bigknoxy/joshbot";
            license = licenses.mit;
            mainProgram = "joshbot";
            platforms = builtins.attrNames assets;
          };
        };
        apps.default = flake-utils.lib.mkApp { drv = packages.joshbot; };
      });
}
