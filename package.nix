{
  buildGoModule,
  self,
}:

buildGoModule {
  pname = "fontui";
  version = self.shortRev or self.dirtyShortRev or "dirty";

  src = ./.;

  vendorHash = "sha256-4Rrx8R8B9ACdiW7/69vAyt0a9dzMxj2RWw3YRUmvr7k=";

  ldflags = [ "-s" ];

}
