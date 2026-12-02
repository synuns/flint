class Flint < Formula
  desc "Version-controlled memory for AI agents (Doltgres-backed, MCP-native)"
  homepage "https://github.com/synuns/flint"
  url "https://github.com/synuns/flint/archive/refs/tags/v1.46.0.tar.gz"
  sha256 "be7f0b680e7dedfee61efab04209cd414ac9fbcb47780f4756dfeca5d83ddd7c"
  license "MIT"

  depends_on "go" => :build

  def install
    ldflags = "-s -w -X github.com/synuns/flint/lib/cli.version=#{version}"
    system "go", "build", *std_go_args(ldflags: ldflags), "./cmd/flint"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/flint --version")
  end
end
