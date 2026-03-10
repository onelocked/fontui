{
  buildGoModule,
  self,
}:

buildGoModule {
  pname = "fontui";
  version = self.shortRev or self.dirtyShortRev or "dirty";

  src = ./.;

  vendorHash = "sha256-61EOgY1FQc7q/iWqoSgj4MYs3/xJaIFUa7Yb7o0r1hw=";

  ldflags = [ "-s" ];

}
