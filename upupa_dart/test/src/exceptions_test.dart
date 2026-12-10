// upupa_dart/test/exceptions_test.dart
import 'package:test/test.dart';
import 'package:upupa_dart/src/exceptions.dart';

void main() {
  group('UpupaException and subclasses', () {
    test('UpupaException formats toString with and without statusCode', () {
      final withoutCode = UpupaException(message: 'Network failure');
      expect(withoutCode, isA<Exception>());
      expect(withoutCode.statusCode, isNull);
      expect(withoutCode.response, isNull);
      expect(withoutCode.toString(), 'UpupaException: Network failure');

      final withCode = UpupaException(
        message: 'Bad payload',
        statusCode: 400,
        response: {'error': 'invalid field'},
      );
      expect(withCode.statusCode, 400);
      expect(withCode.response, {'error': 'invalid field'});
      expect(withCode.toString(), 'UpupaException: [400] Bad payload');
    });

    test(
      'UpupaUnauthorizedException uses default values and supports overrides',
      () {
        final defaultEx = UpupaUnauthorizedException();
        expect(defaultEx, isA<UpupaException>());
        expect(defaultEx.statusCode, 401);
        expect(defaultEx.message, 'Unauthorized access or invalid token.');
        expect(
          defaultEx.toString(),
          'UpupaException: [401] Unauthorized access or invalid token.',
        );

        final customEx = UpupaUnauthorizedException(
          message: 'Token expired',
          statusCode: 401,
          response: {'code': 'TOKEN_EXPIRED'},
        );
        expect(customEx.message, 'Token expired');
        expect(customEx.response, {'code': 'TOKEN_EXPIRED'});
      },
    );

    test(
      'UpupaForbiddenException uses default values and supports overrides',
      () {
        final defaultEx = UpupaForbiddenException();
        expect(defaultEx, isA<UpupaException>());
        expect(defaultEx.statusCode, 403);
        expect(
          defaultEx.message,
          'You do not have permission to access this resource.',
        );
        expect(
          defaultEx.toString(),
          'UpupaException: [403] You do not have permission to access this resource.',
        );
      },
    );

    test(
      'UpupaNotFoundException uses default values and supports overrides',
      () {
        final defaultEx = UpupaNotFoundException();
        expect(defaultEx, isA<UpupaException>());
        expect(defaultEx.statusCode, 404);
        expect(defaultEx.message, 'The requested resource was not found.');
        expect(
          defaultEx.toString(),
          'UpupaException: [404] The requested resource was not found.',
        );
      },
    );

    test('UpupaServerException uses default values and supports overrides', () {
      final defaultEx = UpupaServerException();
      expect(defaultEx, isA<UpupaException>());
      expect(defaultEx.statusCode, 500);
      expect(defaultEx.message, 'Internal server error occurred.');
      expect(
        defaultEx.toString(),
        'UpupaException: [500] Internal server error occurred.',
      );
    });
  });
}
