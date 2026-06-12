package model_test

import (
	"testing"

	"starlink/server/domain/model"
)

func TestTextPayload_OK(t *testing.T) {
	p, err := model.NewTextPayload("hello starlink")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Kind != model.KindText {
		t.Errorf("want KindText, got %v", p.Kind)
	}
	if p.OriginalSize != 14 {
		t.Errorf("want 14, got %d", p.OriginalSize)
	}
}

func TestTextPayload_Empty(t *testing.T) {
	_, err := model.NewTextPayload("")
	if err == nil {
		t.Fatal("expected error for empty text")
	}
}

func TestFilePayload_OK(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03}
	p, err := model.NewFilePayload("test.bin", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Filename != "test.bin" {
		t.Errorf("want test.bin, got %s", p.Filename)
	}
}

func TestFilePayload_EmptyFilename(t *testing.T) {
	_, err := model.NewFilePayload("", []byte{1})
	if err == nil {
		t.Fatal("expected error for empty filename")
	}
}

func TestTransfer_CreatedPending(t *testing.T) {
	p, _ := model.NewTextPayload("hello")
	tr, err := model.NewTransfer("id-1", p, "alice", "bob")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tr.Status() != model.StatusPending {
		t.Errorf("want Pending, got %v", tr.Status())
	}
}

func TestTransfer_MarkDelivered(t *testing.T) {
	p, _ := model.NewTextPayload("hello")
	tr, _ := model.NewTransfer("id-2", p, "alice", "bob")
	if err := tr.MarkDelivered(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tr.Status() != model.StatusDelivered {
		t.Errorf("want Delivered, got %v", tr.Status())
	}
	if tr.DeliveredAt == nil {
		t.Error("DeliveredAt should be set")
	}
}

func TestTransfer_DoubleDelivered(t *testing.T) {
	p, _ := model.NewTextPayload("hello")
	tr, _ := model.NewTransfer("id-3", p, "alice", "bob")
	_ = tr.MarkDelivered()
	if err := tr.MarkDelivered(); err == nil {
		t.Fatal("expected error on double deliver")
	}
}

func TestTransfer_EmptySender(t *testing.T) {
	p, _ := model.NewTextPayload("hello")
	_, err := model.NewTransfer("id-4", p, "", "bob")
	if err == nil {
		t.Fatal("expected error for empty sender")
	}
}

func TestTransfer_EmptyReceiver(t *testing.T) {
	p, _ := model.NewTextPayload("hello")
	_, err := model.NewTransfer("id-5", p, "alice", "")
	if err == nil {
		t.Fatal("expected error for empty receiver")
	}
}
