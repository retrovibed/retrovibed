package eq

//go:generate protoc --proto_path=.proto --go_opt=Meq.proto=github.com/egdaemon/eq/eqpb --go_opt=paths=source_relative --go_out=eqpb eq.proto
