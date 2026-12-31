import VersoManual
import Proof

open Verso Doc
open Verso.Genre Manual

def config : Config where
  emitTeX := false
  emitHtmlSingle := true
  emitHtmlMulti := false

def main := manualMain (%doc Proof) (config := config)
