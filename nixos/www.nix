{
  buildpkgs,
  version,
  pname ? "bit8bytes-www",
}:
buildpkgs.buildGoModule {
  pname = pname;
  version = version;
  src = ./..;

  vendorHash = null;

  subPackages = [ "cmd/www" ];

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
    description = "Landing page for bit8bytes.com";
    homepage = "https://bit8bytes.com";
    maintainers = with maintainers; [
      tobiasgleiter
    ];
  };
}
