import os


def read_secret(name):
    """Citeste din fisierul indicat de NAME_FILE (Docker secrets), altfel din variabila NAME (.env)."""
    path = os.getenv(name + "_FILE")
    if path:
        with open(path, encoding="utf-8") as file:
            return file.read().rstrip("\n")
    return os.getenv(name)