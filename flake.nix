{
  description = "CLI for the Gorse recommender system";

  inputs.nixpkgs.url = "https://channels.nixos.org/nixpkgs-unstable/nixexprs.tar.zst";

  outputs = { self, nixpkgs }:
    let
      forAllSystems = nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ];
    in
    {
      packages = forAllSystems (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          gorse-cli = pkgs.buildGo127Module {
            pname = "gorse-cli";
            version = self.shortRev or "dev";
            src = self;
            vendorHash = "sha256-D/Nq4FPM39KYas4IVQuYu1uiGcAcJrF39sw3nny7Yus=";
            subPackages = [ "." ];
            env.CGO_ENABLED = "0";
            ldflags = [
              "-X github.com/gorse-io/cli/internal.Version=${self.shortRev or "dev"}"
              "-X github.com/gorse-io/cli/internal.GitCommit=${self.rev or "dirty"}"
            ];
            postInstall = ''
              mv "$out/bin/cli" "$out/bin/gorse-cli"
            '';
            meta.mainProgram = "gorse-cli";
          };
        in
        { inherit gorse-cli; default = gorse-cli; });

      checks = forAllSystems (system:
        let pkgs = nixpkgs.legacyPackages.${system}; in
        { smoke = pkgs.runCommand "gorse-cli-smoke" { } ''
            ${self.packages.${system}.default}/bin/gorse-cli --version > "$out" 2>&1
            grep -F 'API version:' "$out"
          ''; });
    };
}
