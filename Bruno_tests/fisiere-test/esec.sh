#!/bin/bash
# Script de test pentru Bruno: se termina cu codul 3, deci task-ul trebuie sa iasa "failed".
echo "pornesc pe $(hostname)"
echo "acest script esueaza intentionat" >&2
exit 3
