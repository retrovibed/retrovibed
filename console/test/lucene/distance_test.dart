import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/lucene/distance.dart';

void main() {
  group('distance', () {
    final List<String> candidates = ['video/mp4', 'audio/ogg', 'video/webm'];

    test('the closest is first', () => expect((candidates..sort(distance('aud'))).first, 'audio/ogg'));
    test('a transposition is forgiven', () => expect((candidates..sort(distance('vidoe/w'))).first, 'video/webm'));
    test('the candidate case is ignored', () => expect((['AUDIO/OGG', 'video/mp4']..sort(distance('aud'))).first, 'AUDIO/OGG'));
  });
}
