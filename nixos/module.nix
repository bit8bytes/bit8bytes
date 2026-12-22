{ self }:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.services.bit8bytes-www;
in
{
  options.services.bit8bytes-www = {
    enable = lib.mkEnableOption "bit8bytes www";
    port = lib.mkOption {
      type = lib.types.port;
      default = 8080;
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.bit8bytes-www = {
      description = "bit8bytes landing page";
      wantedBy = [ "multi-user.target" ];
      serviceConfig = {
        ExecStart = "${self.packages.${pkgs.system}.www}/bin/www server --port ${toString cfg.port}";
        DynamicUser = true;
        Restart = "on-failure";
      };
    };
  };
}
