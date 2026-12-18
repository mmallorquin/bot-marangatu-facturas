# Criterios de entrega

Para cada cambio complejo, concretar resultado, casos de aceptación y exclusiones en el PR o en una copia de esta lista.

- [ ] Reproducir el problema y verificar la solución con una prueba de regresión sintética.
- [ ] Validar el flujo afectado. Según corresponda, comprobar campos dudosos, duplicados, aislamiento por usuario, período y contenido ZIP.
- [ ] Ejecutar desde una copia limpia los controles de CI indicados abajo y registrar cualquier prueba omitida.
- [ ] Revisar git diff y git diff --check, incluidos archivos nuevos. Confirmar que no se exponen datos ni se alteran permisos.
- [ ] Informar cambios, evidencia, riesgos pendientes y cómo revertir el cambio.

~~~sh
test -z "$(gofmt -l .)"
go vet ./...
go test -race ./...
python3 -m unittest discover -s deploy -p 'test_*.py'
sh -n deploy/receive.sh
sh -n deploy/setup-actions.sh
~~~
