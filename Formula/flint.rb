class Flint < Formula
  desc "Version-controlled memory for AI agents (Doltgres-backed, MCP-native)"
  homepage "https://github.com/synuns/flint"
  url "https://github.com/synuns/flint/archive/refs/tags/v1.45.0.tar.gz"
  sha256 "c08bf10ea01be7adc2fe030d583e80d95c98d92456d747b217c597b2eca52eb1"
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
