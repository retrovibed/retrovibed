import 'dart:io';
import 'package:material_ui/material_ui.dart' as m;
import 'package:http/http.dart' as http;
import 'package:retrovibed/httpx.dart' as httpx;
import 'image.cache.dart' as imagecache;

class Image extends m.StatelessWidget {
  final String current;
  final double? size;
  const Image(
    this.current, {
    super.key,
    this.size,
  });

  // builds a disk-cached network image, attaching a silent error listener
  // beforehand so an expected load failure (e.g. missing cover art) doesn't
  // get dumped to the console even though errorBuilder already shows a
  // fallback widget. returns missing when current is unset, which is
  // null unless provided. margin and padding only apply to a loaded image,
  // not to missing.
  static m.Widget? precache(
    m.BuildContext context,
    String current, {
    Map<String, String>? headers,
    double? width,
    double? height,
    m.BoxFit? fit,
    m.EdgeInsets margin = m.EdgeInsets.zero,
    m.EdgeInsets padding = m.EdgeInsets.zero,
    m.Widget? missing,
  }) {
    if (current == "") return missing;

    final pending = imagecache.cached(current, () {
      final options = (headers ?? const {}).entries.map((e) => httpx.Request.header(e.key, e.value)).toList();
      return httpx.get(Uri.parse(current), options: options).then((r) => r.bodyBytes);
    });

    return _CachedImage(
      pending: pending,
      width: width,
      height: height,
      fit: fit,
      margin: margin,
      padding: padding,
      missing: missing ?? m.Icon(m.Icons.image_outlined, size: height),
    );
  }

  @override
  m.Widget build(m.BuildContext context) {
    final missing = m.Icon(m.Icons.image_outlined, size: size);
    return precache(context, current, height: size, missing: missing) ?? missing;
  }
}

// _CachedImage renders pending's disk-cached file once it resolves, and
// missing in the meantime (or if it fails). FutureBuilder already handles
// the async lifecycle off the build path, so no bespoke State is needed.
class _CachedImage extends m.StatelessWidget {
  final Future<File> pending;
  final double? width;
  final double? height;
  final m.BoxFit? fit;
  final m.EdgeInsets margin;
  final m.EdgeInsets padding;
  final m.Widget missing;

  const _CachedImage({
    required this.pending,
    this.width,
    this.height,
    this.fit,
    required this.margin,
    required this.padding,
    required this.missing,
  });

  @override
  m.Widget build(m.BuildContext context) {
    return m.FutureBuilder<File>(
      future: pending,
      builder: (context, snapshot) {
        if (snapshot.hasError) {
          final cause = snapshot.error;
          if (cause is http.Response) {
            print("failed to load image ${cause.statusCode} ${cause.request?.url}");
          } else {
            print("failed to load image ${cause}");
          }
          return missing;
        }

        final file = snapshot.data;
        if (file == null) return missing;

        final provider = m.FileImage(file);
        m.precacheImage(
          provider,
          context,
          onError: (exception, stackTrace) {
            print("unable to cache image ${exception}");
          },
        );

        return m.Container(
          margin: margin,
          padding: padding,
          child: m.Image(
            image: provider,
            width: width,
            height: height,
            fit: fit,
            errorBuilder: (context, exception, stackTrace) => missing,
          ),
        );
      },
    );
  }
}
