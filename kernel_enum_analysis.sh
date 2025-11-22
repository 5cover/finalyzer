#!/usr/bin/env bash
set -euo pipefail

# This script orchestrates a full kernel enum analysis cycle:
# 1. Use KMax to enumerate configurations.
# 2. Build compile_commands.json for each configuration.
# 3. Run finalyzer analyze for each compile database.
# 4. Merge JSON outputs into a Markdown report.

readonly kernel_root=${1:-$(pwd)}
readonly build_root="${kernel_root}/build"
readonly report_dir="${kernel_root}/reports"
readonly final_report="${kernel_root}/kernel_enums_report.md"
readonly finalyzer_bin="${finalyzer_bin:-finalyzer}"
readonly config_src_dir="${config_src_dir:-${kernel_root}/kmax-configs}"

command -v "${finalyzer_bin}" >/dev/null 2>&1 || {
  echo "finalyzer binary not found (finalyzer_bin=${finalyzer_bin}). Build it first." >&2
  exit 1
}

command -v kmax >/dev/null 2>&1 || {
  echo "kmax is required on PATH to enumerate configurations." >&2
  exit 1
}

command -v make >/dev/null 2>&1 || {
  echo "GNU make is required." >&2
  exit 1
}

if [[ ! -d "${kernel_root}" ]]; then
  echo "Kernel root ${kernel_root} does not exist." >&2
  exit 1
fi

mkdir -p "${build_root}" "${report_dir}"

echo "[finalyzer] Discovering configurations with KMax..."
# TODO: Replace the following command with the actual KMax invocation that prints
# one configuration identifier per line. The current command is a placeholder.
mapfile -t config_ids < <(kmax list-configs)

if [[ ${#config_ids[@]} -eq 0 ]]; then
  echo "No configurations found. Adjust the KMax command in the script." >&2
  exit 1
fi

nproc=${NPROC:-$(nproc 2>/dev/null || sysctl -n hw.ncpu)}

report_files=()
for config_id in "${config_ids[@]}"; do
  echo "[finalyzer] Processing configuration ${config_id}"
  build_dir="${build_root}/${config_id}"
  mkdir -p "${build_dir}"

  config_file="${config_src_dir}/${config_id}.config"
  if [[ ! -f "${config_file}" ]]; then
    echo "Missing config file ${config_file}. Provide configs from KMax via config_src_dir." >&2
    exit 1
  fi
  cp "${config_file}" "${build_dir}/.config"

  make -C "${kernel_root}" O="${build_dir}" olddefconfig
  make -C "${kernel_root}" O="${build_dir}" -j"${nproc}" LLVM=1 compile_commands.json

  report_path="${report_dir}/${config_id}.enums.json"
  "${finalyzer_bin}" analyze \
    --compile-commands "${build_dir}/compile_commands.json" \
    --config-id "${config_id}" \
    --out "${report_path}"

  report_files+=("${report_path}")
done

echo "[finalyzer] Merging ${#report_files[@]} reports into ${final_report}"
"${finalyzer_bin}" merge --out "${final_report}" "${report_files[@]}"

echo "[finalyzer] Analysis complete. Report written to ${final_report}"
