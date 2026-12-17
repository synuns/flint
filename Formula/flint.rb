class Flint < Formula
  desc "Version-controlled memory for AI agents (Doltgres-backed, MCP-native)"
  homepage "https://github.com/synuns/flint"
  url "https://github.com/synuns/flint/archive/refs/tags/v1.51.0.tar.gz"
  sha256 "a7bebfdba6371b1afbb072f8337716199d2ab66e065fd6d087aeae495c4ac9f3"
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
