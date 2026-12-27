#Serviciul A&A in python

#Etapa de build 
FROM python:3.13-slim AS build

RUN python -m venv /opt/venv

COPY requirements.txt .

RUN /opt/venv/bin/pip install --no-cache-dir -r requirements.txt && /opt/venv/bin/pip uninstall -y pip


FROM python:3.13-slim

ENV PYTHONDONTWRITEBYTECODE=1 \ 
    PYTHONUNBUFFERED=1 \
    PATH=/opt/venv/bin:$PATH
# nu se mai creeea fisierele __pycache__ in docker 
# se scrie totul intr-un logs al containerului

#folderul in care se afla programul nostru de lucru 
WORKDIR /app

# Serviciul nu ruleaza ca root cream un utilizator auth(uid 10001) facem un fisier logs in care doar acest user auth sa scrie
RUN useradd --create-home --uid 10001 auth && mkdir -p logs && chown -R auth /app

# Dependintele intai Docker refoloseste acest strat cat timp requirements.txt nu se schimba.


#copiem tot ce am facut etapa de build
COPY --from=build /opt/venv /opt/venv
#copiam tot ce este in fiserul nostru local in docker(in folderul /app)
COPY . .


#dupa aceasta comanda "USER auth" toate comenzile se fac in dreptul utilizatorului auth
USER auth

EXPOSE 50051 8082

CMD ["python", "auth_service.py"]
