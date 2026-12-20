import 'package:rapidfuzz/rapidfuzz.dart' as fuzz;

int Function(String a, String b) distance(String p) {
  return (a, b) {
    final String ha = a.length > p.length ? a.substring(0, p.length) : a;
    final String hb = b.length > p.length ? b.substring(0, p.length) : b;
    return fuzz.ratio(p, hb.toLowerCase()).compareTo(fuzz.ratio(p, ha.toLowerCase()));
  };
}
