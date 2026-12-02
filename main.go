package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Sequencial armazena os elementos em um slice (vetor dinamico).
type Sequencial[T any] struct{ dados []T }

func (l *Sequencial[T]) InserirInicio(v T) {
	l.dados = append(l.dados, v)
	copy(l.dados[1:], l.dados[:len(l.dados)-1])
	l.dados[0] = v
}
func (l *Sequencial[T]) InserirMeio(pos int, v T) error {
	if pos < 0 || pos > len(l.dados) {
		return errors.New("posicao invalida")
	}
	l.dados = append(l.dados, v)
	copy(l.dados[pos+1:], l.dados[pos:len(l.dados)-1])
	l.dados[pos] = v
	return nil
}
func (l *Sequencial[T]) Consultar(pos int) (T, error) {
	var zero T
	if pos < 0 || pos >= len(l.dados) {
		return zero, errors.New("posicao invalida")
	}
	return l.dados[pos], nil
}
func (l *Sequencial[T]) Remover(pos int) error {
	if pos < 0 || pos >= len(l.dados) {
		return errors.New("posicao invalida")
	}
	copy(l.dados[pos:], l.dados[pos+1:])
	var zero T
	l.dados[len(l.dados)-1] = zero
	l.dados = l.dados[:len(l.dados)-1]
	return nil
}
func (l *Sequencial[T]) Tamanho() int { return len(l.dados) }

// No e ListaEncadeada representam uma lista simplesmente encadeada.
type No[T any] struct {
	valor T
	prox  *No[T]
}
type ListaEncadeada[T any] struct {
	inicio  *No[T]
	tamanho int
}

func (l *ListaEncadeada[T]) InserirInicio(v T) {
	l.inicio = &No[T]{valor: v, prox: l.inicio}
	l.tamanho++
}
func (l *ListaEncadeada[T]) noNaPosicao(pos int) (*No[T], error) {
	if pos < 0 || pos >= l.tamanho {
		return nil, errors.New("posicao invalida")
	}
	atual := l.inicio
	for i := 0; i < pos; i++ {
		atual = atual.prox
	}
	return atual, nil
}
func (l *ListaEncadeada[T]) InserirMeio(pos int, v T) error {
	if pos < 0 || pos > l.tamanho {
		return errors.New("posicao invalida")
	}
	if pos == 0 {
		l.InserirInicio(v)
		return nil
	}
	anterior, _ := l.noNaPosicao(pos - 1)
	anterior.prox = &No[T]{valor: v, prox: anterior.prox}
	l.tamanho++
	return nil
}
func (l *ListaEncadeada[T]) Consultar(pos int) (T, error) {
	var zero T
	n, err := l.noNaPosicao(pos)
	if err != nil {
		return zero, err
	}
	return n.valor, nil
}
func (l *ListaEncadeada[T]) Remover(pos int) error {
	if pos < 0 || pos >= l.tamanho {
		return errors.New("posicao invalida")
	}
	if pos == 0 {
		l.inicio = l.inicio.prox
	} else {
		ant, _ := l.noNaPosicao(pos - 1)
		ant.prox = ant.prox.prox
	}
	l.tamanho--
	return nil
}
func (l *ListaEncadeada[T]) Tamanho() int { return l.tamanho }

func construirSeq(n int) Sequencial[int] {
	l := Sequencial[int]{dados: make([]int, n)}
	for i := range l.dados {
		l.dados[i] = i
	}
	return l
}
func construirEnc(n int) ListaEncadeada[int] {
	l := ListaEncadeada[int]{}
	for i := n - 1; i >= 0; i-- {
		l.InserirInicio(i)
	}
	return l
}
func medir(repeticoes int, fn func() error) int64 {
	inicio := time.Now()
	for i := 0; i < repeticoes; i++ {
		if err := fn(); err != nil {
			panic(err)
		}
	}
	return time.Since(inicio).Nanoseconds() / int64(repeticoes)
}
func medirOperacao(repeticoes int, preparar func() func() error) int64 {
	var total int64
	for i := 0; i < repeticoes; i++ {
		operacao := preparar()
		inicio := time.Now()
		if err := operacao(); err != nil {
			panic(err)
		}
		total += time.Since(inicio).Nanoseconds()
	}
	return total / int64(repeticoes)
}
func main() {
	arquivo, err := os.Create("resultados.csv")
	if err != nil {
		panic(err)
	}
	defer arquivo.Close()
	w := csv.NewWriter(arquivo)
	defer w.Flush()
	w.Write([]string{"elementos", "operacao", "estrutura", "tempo_ns_por_operacao"})
	for _, n := range []int{1000, 10000, 100000} {
		reps := 30
		pos := n / 2
		seqQuery := construirSeq(n)
		encQuery := construirEnc(n)
		q1 := medir(reps, func() error { _, e := seqQuery.Consultar(pos); return e })
		q2 := medir(reps, func() error { _, e := encQuery.Consultar(pos); return e })
		i1 := medirOperacao(reps, func() func() error { l := construirSeq(n); return func() error { l.InserirInicio(-1); return nil } })
		i2 := medirOperacao(reps, func() func() error { l := construirEnc(n); return func() error { l.InserirInicio(-1); return nil } })
		m1 := medirOperacao(reps, func() func() error { l := construirSeq(n); return func() error { return l.InserirMeio(pos, -1) } })
		m2 := medirOperacao(reps, func() func() error { l := construirEnc(n); return func() error { return l.InserirMeio(pos, -1) } })
		r1 := medirOperacao(reps, func() func() error { l := construirSeq(n); return func() error { return l.Remover(pos) } })
		r2 := medirOperacao(reps, func() func() error { l := construirEnc(n); return func() error { return l.Remover(pos) } })
		for _, linha := range [][]string{{"consulta", "Sequencial", strconv.FormatInt(q1, 10)}, {"consulta", "Encadeada", strconv.FormatInt(q2, 10)}, {"insercao_inicio", "Sequencial", strconv.FormatInt(i1, 10)}, {"insercao_inicio", "Encadeada", strconv.FormatInt(i2, 10)}, {"insercao_meio", "Sequencial", strconv.FormatInt(m1, 10)}, {"insercao_meio", "Encadeada", strconv.FormatInt(m2, 10)}, {"remocao_meio", "Sequencial", strconv.FormatInt(r1, 10)}, {"remocao_meio", "Encadeada", strconv.FormatInt(r2, 10)}} {
			w.Write([]string{strconv.Itoa(n), linha[0], linha[1], linha[2]})
		}
		fmt.Printf("%d elementos: consulta %d/%d ns; inicio %d/%d ns; meio %d/%d ns; remocao %d/%d ns\n", n, q1, q2, i1, i2, m1, m2, r1, r2)
	}
	// Verificacoes simples de tamanho e indices invalidos.
	s := construirSeq(3)
	e := construirEnc(3)
	if s.Tamanho() != 3 || e.Tamanho() != 3 {
		panic("falha no tamanho")
	}
	if _, err := s.Consultar(9); err == nil {
		panic("indice invalido aceito")
	}
	if _, err := e.Consultar(9); err == nil {
		panic("indice invalido aceito")
	}
}
