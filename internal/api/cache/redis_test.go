package cache

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestRedis(t *testing.T) (*Redis, *miniredis.Miniredis) {
	t.Helper()
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return NewRedis(client, time.Minute), server
}

func TestRedisSymbols(t *testing.T) {
	cache, server := newTestRedis(t)

	symbols, ok, err := cache.Symbols(context.Background())
	if err != nil {
		t.Fatalf("Symbols on empty cache: %v", err)
	}
	if ok || len(symbols) != 0 {
		t.Fatalf("Symbols on empty cache = %+v, %v; want miss", symbols, ok)
	}

	want := []Symbol{{Name: "PETR4", Price: 41.01}, {Name: "VALE3", Price: 54.68}}
	if err := cache.SetSymbols(context.Background(), want); err != nil {
		t.Fatalf("SetSymbols: %v", err)
	}
	if ttl := server.TTL(symbolsKey); ttl != time.Minute {
		t.Fatalf("TTL = %v, want %v", ttl, time.Minute)
	}

	got, ok, err := cache.Symbols(context.Background())
	if err != nil {
		t.Fatalf("Symbols: %v", err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("symbols = %+v, want %+v", got, want)
	}

	if err := cache.InvalidateSymbols(context.Background()); err != nil {
		t.Fatalf("InvalidateSymbols: %v", err)
	}
	if _, ok, err := cache.Symbols(context.Background()); err != nil || ok {
		t.Fatalf("Symbols after invalidate = ok:%v err:%v, want miss", ok, err)
	}
}

func TestRedisDefaultTTL(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewRedis(client, 0)

	if err := cache.SetSymbols(context.Background(), []Symbol{{Name: "PETR4", Price: 41.01}}); err != nil {
		t.Fatalf("SetSymbols: %v", err)
	}
	if ttl := server.TTL(symbolsKey); ttl != DefaultSymbolsTTL {
		t.Fatalf("TTL = %v, want %v", ttl, DefaultSymbolsTTL)
	}
}

func TestRedisCorruptSymbols(t *testing.T) {
	cache, server := newTestRedis(t)
	if err := server.Set(symbolsKey, "not json"); err != nil {
		t.Fatalf("seed corrupt cache: %v", err)
	}

	if _, _, err := cache.Symbols(context.Background()); err == nil {
		t.Fatal("Symbols error = nil, want decode error")
	}
}

func TestRedisErrors(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewRedis(client, time.Minute)
	server.Close()

	if _, _, err := cache.Symbols(context.Background()); err == nil {
		t.Fatal("Symbols error = nil, want error")
	}
	if err := cache.SetSymbols(context.Background(), []Symbol{{Name: "PETR4", Price: 41.01}}); err == nil {
		t.Fatal("SetSymbols error = nil, want error")
	}
	if err := cache.InvalidateSymbols(context.Background()); err == nil {
		t.Fatal("InvalidateSymbols error = nil, want error")
	}
}

func TestConnectRedis(t *testing.T) {
	server := miniredis.RunT(t)
	cache, err := ConnectRedis(context.Background(), server.Addr(), "", time.Minute)
	if err != nil {
		t.Fatalf("ConnectRedis: %v", err)
	}
	if err := cache.SetSymbols(context.Background(), []Symbol{{Name: "PETR4", Price: 41.01}}); err != nil {
		t.Fatalf("SetSymbols: %v", err)
	}
	if err := cache.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestConnectRedisUnavailable(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := ConnectRedis(context.Background(), addr, "", time.Minute); err == nil {
		t.Fatal("ConnectRedis error = nil, want error")
	}
}
