import 'package:retrovibed/caching.dart' as fscache;
import 'gated/storage.dart';

export 'gated/gated.dart';
export 'gated/intercept.dart';
export 'gated/scope.dart';
export 'gated/storage.dart';

class _Namespace {
  const _Namespace();

  // the directory the filesystem backed [Storage] persists to.
  fscache.Dir defaultdir() => Storage.defaultdir();
}

const _Namespace gated = _Namespace();
