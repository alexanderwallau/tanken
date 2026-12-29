class Tanken < Formula
  desc "Cheapest fuel stations nearby in your terminal, using clever-tanken.de"
  homepage "https://github.com/alexanderwallau/tanken"
  url "https://github.com/alexanderwallau/tanken.git",
      tag:      "v0.1.0",
      revision: "18a0387035a7c27209971e0bb067f8dd65e4f4d6"
  license "MIT"
  head "https://github.com/alexanderwallau/tanken.git", branch: "main"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w")
  end

  test do
    assert_match "tanken", shell_output("#{bin}/tanken -version")
  end
end
