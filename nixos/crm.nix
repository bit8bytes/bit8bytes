{
  buildpkgs,
  version,
  pname ? "bit8bytes-crm",
}:
buildpkgs.buildGoModule {
  pname = pname;
  version = version;
  src = ./..;

  vendorHash = null;

  subPackages = [ "cmd/crm" ];

  ldflags = [
    "-s"
    "-w"
    "-X main.revision=${version}"
  ];

  env = {
    CGO_ENABLED = "0";
  };

  doCheck = true;
  checkFlags = [ "-short" ];

  meta = with buildpkgs.lib; {
    description = "CRM server for bit8bytes";
    homepage = "https://bit8bytes.com";
    maintainers = with maintainers; [
      tobiasgleiter
    ];
  };
}
