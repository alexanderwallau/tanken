class Tanken < Formula
  desc "Cheapest fuel stations nearby in your terminal, using clever-tanken.de"
  homepage "https://github.com/alexanderwallau/tanken"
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
