#!/bin/bash
set -e

ENV=""
ACTION=""
SERVICE=""
COMPOSE_FILE_DEV="docker/docker-compose.dev.yml"
COMPOSE_FILE_PROD="docker/docker-compose.prod.yml"
COMPOSE_FILE_LOCAL="docker/docker-compose.local.yml"

function usage() {
  echo ""
  echo "Usage: $0 [dev|prod|local] [up|down|build|logs] [service (optional)]"
  echo "Example: $0 dev up"
  echo "         $0 prod logs server-prod"
  echo "         $0 local build"
  echo ""
  exit 1
}

function choose_env() {
  echo "Select environment:"
  select ENV in "dev" "prod" "local"; do
    [[ -n "$ENV" ]] && break
  done
}

function choose_action() {
  echo "Select action:"
  select ACTION in "up" "down" "build" "logs"; do
    [[ -n "$ACTION" ]] && break
  done
}

function choose_service() {
  echo "Enter service name (or leave blank for all):"
  read SERVICE
}

function main() {
  [[ -z "$1" ]] && choose_env || ENV=$1
  [[ -z "$2" ]] && choose_action || ACTION=$2
  [[ "$ACTION" == "logs" && -z "$3" ]] && choose_service || SERVICE=$3

  case "$ENV" in
    dev) COMPOSE_FILE="$COMPOSE_FILE_DEV" ;;
    prod) COMPOSE_FILE="$COMPOSE_FILE_PROD" ;;
    local) COMPOSE_FILE="$COMPOSE_FILE_LOCAL" ;;
    *) usage ;;
  esac

  echo -e "\n\033[1;34m=== Docker Operation ===\033[0m"
  echo "Environment: $ENV"
  echo "Action: $ACTION"
  [[ -n "$SERVICE" ]] && echo "Service: $SERVICE"
  echo ""

  case "$ACTION" in
    up)
      docker compose -f "$COMPOSE_FILE" up -d
      ;;
    down)
      docker compose -f "$COMPOSE_FILE" down
      ;;
    build)
      docker compose -f "$COMPOSE_FILE" build
      ;;
    logs)
      if [[ -n "$SERVICE" ]]; then
        docker logs -f "$SERVICE"
      else
        echo "Service name required for logs"
        exit 1
      fi
      ;;
    *)
      usage
      ;;
  esac
}

main "$@"
