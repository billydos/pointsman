package gse

// fgk.go — адаптивное дерево Хаффмана (Faller-Gallager-Knuth), перенос
// Kernel_7c.dll: init 0x5cf0, update 0x60b0, halve 0x5e60. Дословный
// перенос без оптимизаций: реализация уполовинивания сверена с дампом
// живого кодера.
//
// Инварианты модели: массивы freq/parent/child/symmap длины tsz = 2N-1
// (N — чётное число листьев); лист помечен в child флагом 0x8000,
// символ листа — child & 0x7FFF; parent хранит -1 для root и -2 для
// узлов, инвалидированных пересборкой halve.

// fgkModel — адаптивное дерево FGK: N листьев, tsz узлов, root —
// индекс корня. Дерево живёт в плоских массивах без аллокаций на символ.
type fgkModel struct {
	N      int
	tsz    int
	root   int
	freq   []int
	parent []int
	child  []int
	symmap []int
}

// newFGKModel строит начальное дерево для nsym символов: n округляется
// вверх до чётного, листья freq=1, внутренние узлы собираются парами.
func newFGKModel(nsym int) *fgkModel {
	n := (nsym + 1) & 0xFFE
	m := &fgkModel{
		N:      n,
		tsz:    2*n - 1,
		root:   2*n - 2,
		freq:   make([]int, 2*n-1),
		parent: make([]int, 2*n-1),
		child:  make([]int, 2*n-1),
		symmap: make([]int, n),
	}
	for i := 0; i < n; i++ {
		m.freq[i] = 1
		m.child[i] = 0x8000 | i
	}
	nd, c := n, 0
	for nd < m.tsz {
		m.freq[nd] = m.freq[c] + m.freq[c+1]
		m.child[nd] = c
		m.parent[c] = nd
		m.parent[c+1] = nd
		nd++
		c += 2
	}
	m.parent[m.root] = -1
	for i := 0; i < n; i++ {
		m.symmap[i] = i
	}
	return m
}

// update инкрементирует частоту символа и восстанавливает sibling
// property обменами узлов; при freq[root] >= 0x8000 предварительно
// уполовинивает частоты.
func (m *fgkModel) update(sym int) {
	if m.freq[m.root] >= 0x8000 {
		m.halve()
	}
	node := m.symmap[sym]
	for {
		m.freq[node]++
		f := m.freq[node]
		// обмен: последний узел с freq < f, начиная с node+1
		if node+1 < m.tsz && m.freq[node+1] < f {
			t := node + 2
			for t < m.tsz && m.freq[t] < f {
				t++
			}
			t--
			m.swap(node, t, sym)
			node = t
		}
		p := m.parent[node]
		if p == m.root {
			m.freq[m.root]++
			break
		}
		if p == -1 { // сам root
			break
		}
		node = p
	}
}

// swap обменивает узлы a и b (b > a): дети перепривязываются к новым
// позициям, freq и child меняются местами. Для листа a используется
// symmap[symA] — текущий слот символа sym.
func (m *fgkModel) swap(a, b, symA int) {
	cb := m.child[b]
	if cb&0x8000 != 0 {
		m.symmap[cb&0x7FFF] = a
	} else {
		m.parent[cb] = a
		m.parent[cb+1] = a
	}
	ca := m.child[a]
	if ca&0x8000 != 0 {
		m.symmap[symA] = b
	} else {
		m.parent[ca] = b
		m.parent[ca+1] = b
	}
	m.freq[a], m.freq[b] = m.freq[b], m.freq[a]
	m.child[a], m.child[b] = cb, ca
}

// halve уполовинивает листовые частоты и пересобирает внутренние узлы
// инкрементально — точный перенос 0x5e60: пары детей слева направо,
// memmove-вставка нового узла по порядку частот (сдвиг диапазона на +1
// с коррекцией ссылок сдвигаемых узлов), обмены с листьями выше по
// порядку. Массив parent не сдвигается: детям сдвигаемых узлов делается
// +=1.
func (m *fgkModel) halve() {
	root := m.root
	freq, parent, child, symmap := m.freq, m.parent, m.child, m.symmap
	// фаза 1: листья уполовинить, все родительские ссылки инвалидировать
	for i := 0; i <= root; i++ {
		if child[i]&0x8000 != 0 {
			freq[i] = (freq[i] + 1) >> 1
		}
		parent[i] = -2
	}
	parent[root] = -2
	leavesLeft := m.N
	scan := 0 // поиск следующей пары детей (parent == -2)
	pos := 0  // позиция очередного нового узла
	for {
		// пара детей: первый i >= scan с parent[i] == -2
		for scan < root && parent[scan] != -2 {
			scan++
		}
		if scan >= root {
			break
		}
		left := scan
		right := scan + 1
		scan += 2
		// позиция нового узла: пропустить листья и собранные узлы
		for pos <= root {
			if child[pos]&0x8000 != 0 {
				leavesLeft--
				pos++
			} else if parent[pos] != -2 {
				pos++
			} else {
				break
			}
		}
		newf := freq[left] + freq[right]
		freq[pos] = newf
		ppos := pos // слот, куда записана частота нового узла
		pos++       // следующий поиск позиции с pos+1 (0x5f47)
		node := ppos
		if ppos > 0 && freq[ppos-1] > newf {
			// вставка по порядку: сдвиг диапазона [insert..ppos-1] на +1
			j := ppos - 1
			for j >= 0 && freq[j] > newf {
				// узел j сдвигается на +1: его ссылки корректируются
				if child[j]&0x8000 != 0 {
					symmap[child[j]&0x7FFF]++
				} else {
					parent[child[j]]++
					parent[child[j]+1]++
				}
				j--
			}
			insert := j + 1
			copy(freq[insert+1:ppos+1], freq[insert:ppos])
			copy(child[insert+1:ppos+1], child[insert:ppos])
			node = insert
		} else if leavesLeft > 0 {
			// обмены с листьями: лист с freq < newf выше узла переезжает
			// вниз, узел выдавливается вверх
			scanLeaf := ppos + 1
			for {
				for scanLeaf < root && child[scanLeaf]&0x8000 == 0 {
					scanLeaf++
				}
				if scanLeaf >= root {
					break
				}
				if freq[scanLeaf] >= newf {
					break
				}
				freq[node] = freq[scanLeaf]
				child[node] = child[scanLeaf]
				parent[node] = -2
				symmap[child[scanLeaf]&0x7FFF] = node
				child[scanLeaf] = 0
				leavesLeft--
				node++
				scanLeaf = node + 1
			}
			if node != ppos {
				pos = node + 1 // узел поднялся обменами: продолжить выше (0x6063)
			}
		}
		// финализация нового узла
		freq[node] = newf
		child[node] = left
		parent[left] = node
		parent[right] = node
	}
	parent[root] = -1
}

// readSymbol читает символ спуском по дереву от root: по биту на узел,
// val = child[узел], следующий узел = val + бит, до листа (флаг 0x8000).
func readSymbol(br *bitReader, m *fgkModel) int {
	node := m.root
	val := m.child[node]
	for val&0x8000 == 0 {
		bit := br.getbit()
		nxt := val + bit
		val = m.child[nxt]
	}
	sym := val & 0x7FFF
	m.update(sym)
	return sym
}
