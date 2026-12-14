#!/usr/bin/env python3
"""Dibuja los comprobantes ficticios de esta carpeta a partir de esperado.json.

Los datos son inventados: no hay comprobantes ni contribuyentes reales. Necesita Google Chrome
(dibuja el HTML) y sips (gira la imagen), los dos en macOS. Uso: python3 tests/fixtures/generar.py
"""

import json
import subprocess
import tempfile
from pathlib import Path

HERE = Path(__file__).parent
CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
SIZE = (820, 1060)

# Cómo se "fotografió" cada comprobante: estilo extra del papel y giro final en grados.
SHOTS: dict[str, tuple[str, int]] = {
    "factura-07-inclinada.png": ("transform: rotate(3deg) scale(.92); filter: blur(.5px);", 0),
    "factura-08-acostada.png": ("", 90),
    "ilegible.png": ("filter: blur(16px) contrast(.6);", 0),
}

PAGE = """<!doctype html><meta charset="utf-8"><style>
body {{ margin: 0; background: #8a8478; font: 15px/1.45 Helvetica, Arial, sans-serif; }}
.papel {{ width: 700px; margin: 40px auto; padding: 28px 32px; background: #fbfaf6; color: #1c1c1c; {style} }}
h1 {{ font-size: 22px; margin: 0; }} .caja {{ border: 2px solid #1c1c1c; padding: 10px 14px; text-align: center; }}
.fila {{ display: flex; justify-content: space-between; gap: 24px; }} table {{ width: 100%; border-collapse: collapse; margin: 18px 0; }}
td, th {{ border: 1px solid #555; padding: 6px 8px; text-align: right; }} td:first-child, th:first-child {{ text-align: left; }}
small {{ color: #555; }}
</style><div class="papel">{body}</div>"""

INVOICE = """<div class="fila"><div><h1>{razon_social_emisor}</h1><small>Venta de artículos varios · Asunción, Paraguay</small></div>
<div class="caja">TIMBRADO N° {timbrado}<br>RUC: {ruc_emisor}<br><b>FACTURA</b><br>N° {numero}</div></div>
<p>Fecha de emisión: {fecha_larga} &nbsp;·&nbsp; Condición de venta: {condicion_larga}</p>
<p>Nombre o razón social: Cliente de Prueba &nbsp;·&nbsp; RUC/CI: 0000000-0</p>
<table><tr><th>Descripción</th><th>Exentas</th><th>5%</th><th>10%</th></tr>
<tr><td>Artículos varios</td><td>{exentas}</td><td>{gravada_5}</td><td>{gravada_10}</td></tr>
<tr><td>Subtotales</td><td>{exentas}</td><td>{gravada_5}</td><td>{gravada_10}</td></tr></table>
<p><b>Total a pagar: Gs. {total}</b></p>
<p>Liquidación del IVA: (5%) {iva_5} &nbsp; (10%) {iva_10} &nbsp; Total IVA: {iva_total}</p>
<small>Documento ficticio para pruebas de software. Sin valor fiscal.</small>"""

SHOPPING_LIST = """<h1>Lista del súper</h1><p>2 kg de harina<br>1 docena de huevos<br>Yerba<br>Detergente<br>
Pan para el desayuno</p><p>No olvidar: llamar al plomero el martes.</p>"""


def gs(amount: int) -> str:
    return f"{amount:,}".replace(",", ".")


def invoice_body(inv: dict) -> str:
    year, month, day = inv["fecha"].split("-")
    amounts = {key: gs(inv[key]) for key in ("exentas", "gravada_5", "gravada_10", "iva_5", "iva_10", "total")}
    return INVOICE.format(
        **{**inv, **amounts},
        fecha_larga=f"{day}/{month}/{year}",
        condicion_larga="Crédito" if inv["condicion"] == "credito" else "Contado",
        iva_total=gs(inv["iva_5"] + inv["iva_10"]),
    )


def render(name: str, body: str) -> None:
    style, turn = SHOTS.get(name, ("", 0))
    target = HERE / name
    with tempfile.NamedTemporaryFile("w", suffix=".html", encoding="utf-8") as page:
        page.write(PAGE.format(style=style, body=body))
        page.flush()
        subprocess.run(
            [CHROME, "--headless=new", "--hide-scrollbars", f"--window-size={SIZE[0]},{SIZE[1]}",
             f"--screenshot={target}", f"file://{page.name}"],
            check=True, capture_output=True,
        )
    if turn:
        subprocess.run(["sips", "-r", str(turn), str(target)], check=True, capture_output=True)


def main() -> None:
    expected = json.loads((HERE / "esperado.json").read_text(encoding="utf-8"))
    sample = next(inv for inv in expected.values() if inv["es_comprobante"])
    for name, inv in expected.items():
        if inv["es_comprobante"]:
            render(name, invoice_body(inv))
        elif name.startswith("ilegible"):
            render(name, invoice_body(sample))  # una factura cualquiera, desenfocada hasta no leerse
        else:
            render(name, SHOPPING_LIST)


if __name__ == "__main__":
    main()
