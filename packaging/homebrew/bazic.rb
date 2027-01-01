class Bazic < Formula
  desc "Native compiled LLVM programming language with ARC, full-stack web, GPU graphics, and Axiom-PM"
  homepage "https://bazicsodl.github.io/baziclang-/"
  version "1.1.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/bazicsodl/baziclang-/releases/download/v1.1.0/bazic-darwin-arm64.tar.gz"
      sha256 "49b9500b1721c28434556fd44759c42a859f0b2171ee756387befe415e17e192"
    else
      url "https://github.com/bazicsodl/baziclang-/releases/download/v1.1.0/bazic-darwin-amd64.tar.gz"
      sha256 "c93b8704b75af913fa4f178de5917f912c6a422c69d04feff65b11430bc85bf0"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/bazicsodl/baziclang-/releases/download/v1.1.0/bazic-linux-arm64.tar.gz"
      sha256 "ba71725917a409af901edf3f43009f309412bf75508955ebb4356830b5df5e2f"
    else
      url "https://github.com/bazicsodl/baziclang-/releases/download/v1.1.0/bazic-linux-amd64.tar.gz"
      sha256 "9ac80cdfaf5aa7862cf0d4eb529855eaaca2db34117459accea3323c8c582b40"
    end
  end

  def install
    libexec.install Dir["*"]
    %w[bazic bazc bazlsp axiom-pm axiom-registry].each do |tool|
      (bin/tool).write_env_script libexec/tool, BAZIC_HOME: libexec
    end
  end

  test do
    assert_match "bazic v1.1.0", shell_output("#{bin}/bazic version")
  end
end
