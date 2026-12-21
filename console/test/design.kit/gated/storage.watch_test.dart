import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/gated.dart';

void main() {
  group('GatedStorage.watch', () {
    test('reports a set for the watched id', () {
      final storage = GatedStorage.memory();
      final seen = <bool>[];
      final sub = storage.watch('a').listen(seen.add);

      storage.set('a', true);

      expect(seen, equals([true]));
      sub.cancel();
    });

    test('ignores changes to other ids', () {
      final storage = GatedStorage.memory();
      final seen = <bool>[];
      final sub = storage.watch('a').listen(seen.add);

      storage.set('b', true);

      expect(seen, isEmpty);
      sub.cancel();
    });

    test('reports false to every watcher on clear', () {
      final storage = GatedStorage.memory({'a': true, 'b': true});
      final seen = <String>[];
      final a = storage.watch('a').listen((v) => seen.add('a:$v'));
      final b = storage.watch('b').listen((v) => seen.add('b:$v'));

      storage.clear();

      expect(seen, equals(['a:false', 'b:false']));
      expect(storage.get('a'), isFalse);
      a.cancel();
      b.cancel();
    });

    test('does not replay the current value to a new watcher', () {
      final storage = GatedStorage.memory({'a': true});
      final seen = <bool>[];
      final sub = storage.watch('a').listen(seen.add);

      expect(seen, isEmpty);
      sub.cancel();
    });

    test('set after dispose is persisted and does not throw', () {
      final storage = GatedStorage.memory();
      storage.dispose();

      storage.set('a', true);

      expect(storage.get('a'), isTrue);
    });
  });
}
