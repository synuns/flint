class Flint < Formula
  desc "Version-controlled memory for AI agents (Doltgres-backed, MCP-native)"
  homepage "https://github.com/synuns/flint"
  url "https://github.com/synuns/flint/archive/refs/tags/v1.47.1.tar.gz"
  sha256 "183018f055cd69171a5d1635ccc572ff4497750fe258b4e4020624b2d7a4cd90"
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
