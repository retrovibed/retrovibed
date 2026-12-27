import 'genres.dart';

// A set of genres stored in a uuid, it is a bloom filter of 128 bits. the layout must match
// retroapi/ddiscapi/genre.set.go: the low 7 bits of each of the first 8 bytes of the genre are the
// bits it sets, bit n is bit (n % 8) of byte (n / 8).
abstract class genreset {
  static List<int> _bytes(String uuid) {
    final hex = uuid.replaceAll('-', '');
    if (hex.length != 32) return List.filled(16, 0);
    return List.generate(16, (i) => int.tryParse(hex.substring(i * 2, i * 2 + 2), radix: 16) ?? 0);
  }

  static bool contains(String set, String genre) {
    final bits = _bytes(set);
    return _bytes(genre).take(8).map((b) => b & 0x7f).every((n) => bits[n ~/ 8] & (1 << (n % 8)) != 0);
  }

  // the slugs of the known genres in the set.
  static List<String> slugs(String set) {
    return allGenres.entries.where((e) => contains(set, e.value)).map((e) => e.key).toList();
  }
}
