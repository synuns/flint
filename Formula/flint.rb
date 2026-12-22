class Flint < Formula
  desc "Version-controlled memory for AI agents (Doltgres-backed, MCP-native)"
  homepage "https://github.com/synuns/flint"
  url "https://github.com/synuns/flint/archive/refs/tags/v1.53.0.tar.gz"
  sha256 "e43daf8ff92520a2e48a2eeb14aff1e949465c5b1dcccf4feabaf698afdbfb4a"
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
