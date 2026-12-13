// upupa_dart/lib/src/services/realtime_service.dart
import 'dart:async';
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'base_service.dart';

class RealtimeEvent {
  final String event;
  final Map<String, dynamic> data;

  RealtimeEvent({required this.event, required this.data});
}

class RealtimeService extends BaseService {
  RealtimeService(super.client);

  Stream<RealtimeEvent> subscribe({String? topic}) async* {
    final base = client.baseUrl.replaceAll(RegExp(r'/+$'), '');
    final uri = Uri.parse('$base/api/v1/realtime').replace(
      queryParameters: topic != null && topic.isNotEmpty
          ? {'topic': topic}
          : null,
    );

    final request = http.Request('GET', uri);
    request.headers.addAll(client.buildHeaders());
    request.headers['Accept'] = 'text/event-stream';

    final streamed = await client.sendStreamed(request);
    if (streamed.statusCode < 200 || streamed.statusCode >= 300) {
      final body = await streamed.stream.bytesToString();
      handleResponse(http.Response(body, streamed.statusCode));
      return;
    }

    String currentEvent = 'message';
    final dataLines = <String>[];

    final lines = streamed.stream
        .transform(utf8.decoder)
        .transform(const LineSplitter());

    await for (final line in lines) {
      if (line.isEmpty) {
        if (dataLines.isNotEmpty) {
          final rawData = dataLines.join('\n');
          Map<String, dynamic> parsed;
          try {
            final decoded = jsonDecode(rawData);
            parsed = decoded is Map<String, dynamic>
                ? decoded
                : {'value': decoded};
          } catch (_) {
            parsed = {'raw': rawData};
          }
          yield RealtimeEvent(event: currentEvent, data: parsed);
          currentEvent = 'message';
          dataLines.clear();
        }
        continue;
      }

      if (line.startsWith('event:')) {
        currentEvent = line.substring(6).trim();
      } else if (line.startsWith('data:')) {
        dataLines.add(line.substring(5).trim());
      }
    }
  }
}
