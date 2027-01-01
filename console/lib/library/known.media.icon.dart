import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media/media.pb.dart';
import 'package:retrovibed/mimex.dart' as mimex;
import 'api.dart' as api;
import 'api.scope.dart';

class KnownMediaIcon extends StatelessWidget {
  final Media media;
  final double size;

  const KnownMediaIcon(this.media, {super.key, this.size = 24});

  @override
  Widget build(BuildContext context) {
    final fallback = Icon(mimex.icon(media.mimetype), size: size);

    return FutureBuilder<api.Known>(
      future: api.known.autodetect(media, get: context.apilibrary.known.get, options: [context.authz.meta.request]),
      builder: (context, snapshot) {
        final image = snapshot.data?.image ?? "";
        if (image.isEmpty) return fallback;

        return ClipRRect(
          borderRadius: BorderRadius.circular(size / 4),
          child:
              ds.Image.precache(
                context,
                image,
                headers: authn.AuthedEndpoint.headers(context, image),
                width: size,
                height: size,
                fit: BoxFit.cover,
                missing: fallback,
              ) ??
              fallback,
        );
      },
    );
  }
}
