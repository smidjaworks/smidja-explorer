package main

import (
	"encoding/binary"
	"math"
)

// msg is one protobuf message being written: fields in the order added.
// Only the wire types ONNX's messages use here: varints and length-delimited.
type msg []byte

func (m *msg) tag(field, wire int) {
	*m = binary.AppendUvarint(*m, uint64(field<<3|wire))
}

// varint adds an integer field (int32, int64 and enums are all varints).
func (m *msg) varint(field int, v int64) {
	m.tag(field, 0)
	*m = binary.AppendUvarint(*m, uint64(v))
}

// bytes adds a length-delimited field: a string, raw bytes or a message.
func (m *msg) bytes(field int, b []byte) {
	m.tag(field, 2)
	*m = binary.AppendUvarint(*m, uint64(len(b)))
	*m = append(*m, b...)
}

func (m *msg) str(field int, s string) { m.bytes(field, []byte(s)) }

func (m *msg) sub(field int, sub msg) { m.bytes(field, sub) }

// ONNX element types (onnx.proto, TensorProto.DataType).
const (
	typeFloat   = 1
	typeInt8    = 3
	typeInt64   = 7
	typeFloat16 = 10
)

// ONNX attribute types (AttributeProto.AttributeType).
const (
	attrInt  = 2
	attrInts = 7
)

// dim is one dimension of a shape: a fixed size, or a name when it varies.
type dim struct {
	size  int64
	param string
}

// valueInfo is a graph input or output: name, element type and shape.
func valueInfo(name string, elem int64, dims ...dim) msg {
	var shape msg
	for _, d := range dims {
		var one msg
		if d.param != "" {
			one.str(2, d.param)
		} else {
			one.varint(1, d.size)
		}
		shape.sub(1, one)
	}
	var tensor msg
	tensor.varint(1, elem)
	tensor.sub(2, shape)
	var typ msg
	typ.sub(1, tensor)
	var vi msg
	vi.str(1, name)
	vi.sub(2, typ)
	return vi
}

// floats is an initializer of float32 values with the given shape.
func floats(name string, values []float32, dims ...int64) msg {
	raw := make([]byte, 0, 4*len(values))
	for _, v := range values {
		raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(v))
	}
	var t msg
	for _, d := range dims {
		t.varint(1, d)
	}
	t.varint(2, typeFloat)
	t.str(8, name)
	t.bytes(9, raw)
	return t
}

// attr is a node attribute: an integer, or a list of them.
type attr struct {
	name string
	i    int64
	ints []int64
}

// node is one operator of the graph.
func node(op string, in, out []string, attrs ...attr) msg {
	var n msg
	for _, s := range in {
		n.str(1, s)
	}
	for _, s := range out {
		n.str(2, s)
	}
	n.str(4, op)
	for _, a := range attrs {
		var am msg
		am.str(1, a.name)
		if a.ints != nil {
			for _, v := range a.ints {
				am.varint(8, v)
			}
			am.varint(20, attrInts)
		} else {
			am.varint(3, a.i)
			am.varint(20, attrInt)
		}
		n.sub(5, am)
	}
	return n
}

// graph holds the parts of a GraphProto.
type graph struct {
	nodes, inits, inputs, outputs []msg
}

// model is the whole ModelProto at ONNX IR 8, opset 13.
func model(name string, g graph) []byte {
	var gm msg
	for _, n := range g.nodes {
		gm.sub(1, n)
	}
	gm.str(2, name)
	for _, t := range g.inits {
		gm.sub(5, t)
	}
	for _, v := range g.inputs {
		gm.sub(11, v)
	}
	for _, v := range g.outputs {
		gm.sub(12, v)
	}
	var opset msg
	opset.str(1, "")
	opset.varint(2, 13)
	var m msg
	m.varint(1, 8)
	m.str(2, "reflib tinyonnx")
	m.sub(7, gm)
	m.sub(8, opset)
	return m
}
