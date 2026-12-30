import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


class CompareTest(unittest.TestCase):
    def test_timed_run_checks_requested_file_after_samples(self):
        script = Path(__file__).with_name("compare.py").resolve()
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            data = root / "data"
            samples = data / "samples"
            samples.mkdir(parents=True)
            for i in range(12):
                (samples / f"measurements-{i}.txt").write_text("sample")
                (samples / f"measurements-{i}.out").write_text("sample")
            for name in ("onebrc", "data/onebrc-go", "data/onebrc-cpp"):
                (root / name).symlink_to("/bin/cat")
            (data / "123.txt").write_text("input")
            (data / "123.out").write_text("different")

            run = subprocess.run(
                [sys.executable, script, "123", "1"], cwd=root, capture_output=True, text=True
            )
            self.assertNotEqual(run.returncode, 0)
            self.assertIn("wrong output for data/123.txt", run.stderr)


if __name__ == "__main__":
    unittest.main()
