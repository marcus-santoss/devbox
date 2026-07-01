#!/usr/bin/env python3
import argparse
import subprocess
import sys
import os
from pathlib import Path

DEFAULT_ACTIONS = {
    "up": "up -d",
    "down": "down -t0",
    "logs": "logs -f",
    "status": "ps",
}

DEFAULT_RUNTIME = "docker compose"

COLORS = {
    "GREEN": "\033[0;32m",
    "BLUE": "\033[0;34m",
    "YELLOW": "\033[1;33m",
    "RED": "\033[0;31m",
    "NC": "\033[0m",
}


def get_compose_files(base_dir: Path):
    containers = []
    for entry in os.listdir(base_dir):
        entry_path = base_dir / entry
        if entry_path.is_dir():
            for file in os.listdir(entry_path):
                file_path = entry_path / file
                if (
                    not file_path.exists()
                    or file_path.is_dir()
                    or file_path.name.startswith("__")
                    or file_path.suffix not in [".yaml", ".yml"]
                ):
                    continue
                container = file_path.stem
                category = entry_path.name
                containers.append((container, file_path.resolve(), category))
        else:
            if (
                not entry_path.exists()
                or entry_path.is_dir()
                or entry_path.name.startswith("__")
                or entry_path.suffix not in [".yaml", ".yml"]
            ):
                continue
            container = entry_path.stem
            containers.append((container, entry_path.resolve(), None))
    return sorted(containers, key=lambda x: (x[2] or "", x[0]))


def generate_aliases(
    base_dir: Path, output_file: Path, runtime_config: dict = None, actions: dict = None
):
    runtime_config = runtime_config or {}
    actions = actions or DEFAULT_ACTIONS

    containers = get_compose_files(base_dir)

    with output_file.open("w") as fp:
        for container, path, _ in containers:
            runtime = runtime_config.get(container, DEFAULT_RUNTIME)
            base_cmd = f"{runtime} -f {path}"

            fp.write(f"# {container.upper():-<100}\n")
            for action, command in actions.items():
                alias_name = f"{container}.{action}"
                fp.write(f'alias {alias_name}="{base_cmd} {command}"\n')
            fp.write("\n")


def is_running(base_dir: Path, service: str):
    file_path = base_dir / f"{service}.yaml"
    if not file_path.exists():
        return None
    try:
        result = subprocess.run(
            ["docker", "ps", "--format", "{{.Names}}"],
            capture_output=True,
            text=True,
            timeout=10,
        )
        containers = result.stdout.strip().split("\n")
        for name in containers:
            if name.startswith(service):
                return True
        return False
    except Exception:
        return None
    try:
        result = subprocess.run(
            ["docker", "ps", "--format", "json", "--filter", f"name={service}"],
            capture_output=True,
            text=True,
            timeout=10,
        )
        if result.stdout.strip():
            return True
        containers = subprocess.run(
            ["docker", "ps", "-a", "--format", "json"],
            capture_output=True,
            text=True,
            timeout=10,
        ).stdout
        for line in containers.split("\n"):
            if line.strip() and service in line.lower():
                if '"running"' in line.lower() or '"Up"' in line:
                    return True
        return False
    except Exception:
        return None
    try:
        result = subprocess.run(
            ["docker", "compose", "-f", str(file_path), "ps", "--format", "json"],
            capture_output=True,
            text=True,
            timeout=10,
        )
        if not result.stdout.strip():
            return False
        import json

        for line in result.stdout.strip().split("\n"):
            if line.strip():
                try:
                    data = json.loads(line)
                    if data.get("State", "").lower() == "running":
                        return True
                except json.JSONDecodeError:
                    if "running" in line.lower():
                        return True
        return False
    except Exception:
        return None


def list_services(base_dir: Path):
    containers = get_compose_files(base_dir)

    print(f"{COLORS['BLUE']}Serviços disponíveis:{COLORS['NC']}")
    print("")
    print(f"{COLORS['YELLOW']}{'CATEGORIA':<15} {'SERVIÇO':<20} STATUS{COLORS['NC']}")
    print("─" * 50)

    current_category = None
    for container, path, category in containers:
        if category != current_category:
            current_category = category
            if category:
                print(f"\n{COLORS['BLUE']}[{category}]{COLORS['NC']}")

        status = is_running(base_dir, container)
        if status != True:
	        continue

        #if status is True:
            #status_str = f"{COLORS['GREEN']}running{COLORS['NC']}"
        #elif status is False:
        #    status_str = f"{COLORS['RED']}stopped{COLORS['NC']}"
        #else:
        #   status_str = f"{COLORS['YELLOW']}unknown{COLORS['NC']}"

        status_str = f"{COLORS['NC']}running{COLORS['NC']}"
        cat_display = (category + ":") if category else ""
        print(f"{cat_display:<15} {container:<20} {status_str}")


def find_service_file(base_dir: Path, service: str):
    file_path = base_dir / f"{service}.yaml"
    if file_path.exists():
        return file_path
    for entry in os.listdir(base_dir):
        entry_path = base_dir / entry
        if entry_path.is_dir():
            file_path = entry_path / f"{service}.yaml"
            if file_path.exists():
                return file_path
    return None


def show_service(base_dir: Path, service: str):
    file_path = find_service_file(base_dir, service)
    if not file_path.exists():
        print(f"Serviço '{service}' não encontrado")
        return 1

    print(f"{COLORS['BLUE']}=== {service} ==={COLORS['NC']}")
    print("")

    try:
        result = subprocess.run(
            ["docker", "compose", "-f", str(file_path), "config", "--services"],
            capture_output=True,
            text=True,
            timeout=10,
        )
        services = result.stdout.strip().split("\n") if result.stdout.strip() else []

        print(f"{COLORS['GREEN']}Containers:{COLORS['NC']}")
        for s in services:
            status = is_running(base_dir, service)
            if status:
                print(f"  {COLORS['GREEN']}●{COLORS['NC']} {s}")
            else:
                print(f"  {COLORS['RED']}○{COLORS['NC']} {s}")

        print("")
        print(f"{COLORS['YELLOW']}Portas:{COLORS['NC']}")
        result = subprocess.run(
            ["docker", "compose", "-f", str(file_path), "config"],
            capture_output=True,
            text=True,
            timeout=10,
        )
        ports_found = False
        for line in result.stdout.split("\n"):
            stripped = line.strip()
            if stripped.startswith('- "') or stripped.startswith('- "-'):
                ports_found = True
                port = stripped[2:].split(":")[0]
                print(f"  {port}")
            elif "published:" in stripped and not stripped.startswith("#"):
                port = stripped.split(":")[-1].strip().strip('"')
                print(f"  {port}")

        if not ports_found and not any(
            "published:" in l for l in result.stdout.split("\n")
        ):
            print("  (nenhuma porta exposta)")

    except Exception as e:
        print(f"Erro ao ler configuração: {e}")

    return 0


def run_action(base_dir: Path, service: str, action: str):
    file_path = find_service_file(base_dir, service)
    if not file_path.exists():
        print(f"Serviço '{service}' não encontrado")
        return 1

    commands = {
        "up": ["up", "-d"],
        "down": ["down", "-t0"],
        "start": ["up", "-d"],
        "stop": ["down", "-t0"],
        "logs": ["logs", "-f"],
        "status": ["ps"],
    }

    cmd = ["docker", "compose", "-f", str(file_path)] + commands.get(action, ["ps"])

    if action == "logs":
        try:
            subprocess.run(cmd)
        except KeyboardInterrupt:
            pass
        return 0

    result = subprocess.run(cmd, capture_output=False)
    return result.returncode


def main():
    parser = argparse.ArgumentParser(description="DevBox - Gestão de Containers")
    parser.add_argument("--base-dir", type=Path, help="Diretório com arquivos YAML")
    parser.add_argument("--output", type=Path, help="Arquivo de saída para aliases")

    subparsers = parser.add_subparsers(dest="command", help="Comandos")

    subparsers.add_parser("list", help="Lista todos os serviços")
    subparsers.add_parser("ls", help="Lista todos os serviços")

    parser_show = subparsers.add_parser("show", help="Mostra info do serviço")
    parser_show.add_argument("service", help="Nome do serviço")

    parser_ports = subparsers.add_parser("ports", help="Mostra portas do serviço")
    parser_ports.add_argument("service", help="Nome do serviço")

    parser_start = subparsers.add_parser("start", help="Inicia um serviço")
    parser_start.add_argument("service", help="Nome do serviço")

    parser_stop = subparsers.add_parser("stop", help="Para um ou todos os serviços")
    parser_stop.add_argument("service", nargs="?", help="Nome do serviço ou 'all'")

    parser_logs = subparsers.add_parser("logs", help="Mostra logs do serviço")
    parser_logs.add_argument("service", help="Nome do serviço")

    parser_status = subparsers.add_parser("status", help="Mostra status do serviço")
    parser_status.add_argument("service", help="Nome do serviço")

    subparsers.add_parser("generate-aliases", help="Gera arquivo de aliases")

    args = parser.parse_args()

    base_dir = args.base_dir or Path.home() / "Containers" / "compose"

    if not base_dir.exists():
        print(f"Diretório não encontrado: {base_dir}")
        print("Especifique com --base-dir")
        sys.exit(1)

    if args.command == "generate-aliases" or args.command is None and args.output:
        output = args.output or Path.home() / "Containers" / "cli" / "aliases.sh"
        generate_aliases(base_dir, output)
        print(f"\n✅ Arquivo de aliases gerado em: {output}")
        print(f"👉 Adicione ao seu ~/.bashrc ou ~/.zshrc:\n\n    source {output}\n")
        return

    if args.command in ["list", "ls"]:
        list_services(base_dir)
        return

    if args.command == "show":
        show_service(base_dir, args.service)
        return

    if args.command == "ports":
        file_path = find_service_file(base_dir, args.service)
        if not file_path:
            print(f"Serviço '{args.service}' não encontrado")
            sys.exit(1)

        result = subprocess.run(
            ["docker", "compose", "-f", str(file_path), "config"],
            capture_output=True,
            text=True,
            timeout=10,
        )
        print(f"{COLORS['YELLOW']}Portas do {args.service}:{COLORS['NC']}")

        for line in result.stdout.split("\n"):
            stripped = line.strip()
            if "published:" in stripped:
                port = stripped.split("published:")[-1].strip().strip('"')
                print(f"  {port}")
            elif stripped.startswith('- "') and ":" in stripped:
                port = stripped[2:].split(":")[0]
                print(f"  {port}")
        return

    if args.command == "stop" and args.service == "all":
        containers = get_compose_files(base_dir)
        running = []
        for container, path, _ in containers:
            if is_running(base_dir, container):
                running.append((container, path))
        if not running:
            print(f"{COLORS['YELLOW']}Nenhum serviço em execução{COLORS['NC']}")
            return
        print(f"{COLORS['YELLOW']}Parando {len(running)} serviço(s)...{COLORS['NC']}")
        for container, path in running:
            print(f"  Parando {container}...")
            subprocess.run(["docker", "compose", "-f", str(path), "down", "-t0"])
        print(f"{COLORS['GREEN']}Todos os serviços foram parados{COLORS['NC']}")
        return

    if args.command in ["start", "stop", "logs", "status"]:
        if not args.service:
            print("Nome do serviço é obrigatório")
            sys.exit(1)
        run_action(base_dir, args.service, args.command)
        return

    print(f"{COLORS['BLUE']}DevBox - Gestão de Containers{COLORS['NC']}")
    print("")
    print(f"{COLORS['GREEN']}Uso:{COLORS['NC']}")
    print("  devbox list              - Lista todos os serviços")
    print("  devbox start <serviço>   - Inicia um serviço")
    print("  devbox stop <serviço>    - Para um serviço")
    print("  devbox stop all          - Para todos os serviços")
    print("  devbox logs <serviço>    - Mostra logs")
    print("  devbox status <serviço>  - Mostra status")
    print("  devbox show <serviço>    - Mostra informações")
    print("  devbox ports <serviço>  - Mostra portas")
    print("  devbox generate-aliases  - Gera arquivo de aliases")
    print("")
    print(f"{COLORS['YELLOW']}Exemplos:{COLORS['NC']}")
    print("  devbox list")
    print("  devbox start postgres")
    print("  devbox stop redis")
    print("  devbox stop all")
    print("  devbox show minio")


if __name__ == "__main__":
    main()
