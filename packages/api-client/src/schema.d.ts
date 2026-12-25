// Generated from api/openapi.yaml by `task generate:web-client`. Do not edit.

export interface paths {
    "/auth/signup": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the sign-up settings
         * @description Tells the app whether anyone may create an account with an email address and a password.
         */
        get: operations["getSignupSettings"];
        put?: never;
        /**
         * Sign up
         * @description Creates an account and signs it in. Sign-up is closed unless the operator opened it. While it is closed, a request with a JSON body gets `signup_closed`, whatever the fields hold, so the answer says nothing about an address.
         */
        post: operations["signup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/login": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Log in
         * @description Checks the password and starts a session. An account with a second factor also needs a `code` or a `recovery_code`, see Owners.
         */
        post: operations["login"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/oidc": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the OpenID Connect settings
         * @description Tells the login page whether the operator set up a provider, and how to name it.
         */
        get: operations["getOidcSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/oidc/login": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Start the sign-in at the provider
         * @description Starts the authorization code flow with PKCE and answers with a redirect to the provider. The
         *     login page links here, the browser navigates, and no script calls it. The state of the flow
         *     lives in a short-lived cookie.
         */
        get: operations["startOidcLogin"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/oidc/callback": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Finish the sign-in at the provider
         * @description The provider returns the browser here. The answer is always a redirect into the app: to the
         *     start page with the cookies of a session, or to the login page with `?error=oidc`. One
         *     owner is found, linked or created by the issuer and the subject. An address links to an
         *     existing owner, or creates one, only when the provider says it is verified. When the
         *     operator requires a claim, every sign-in is refused whose ID token does not hold it.
         */
        get: operations["finishOidcLogin"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/logout": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Log out
         * @description Ends the session and clears the cookies.
         */
        post: operations["logout"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the signed-in owner
         * @description The owner of the session.
         */
        get: operations["getMe"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/totp/setup": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start the second factor
         * @description Makes a new secret and returns it with its `otpauth://` URI. A setup that was started before and not confirmed is replaced. The second factor is not on until `confirmTotp` accepts a code.
         */
        post: operations["startTotpSetup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/totp/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirm the second factor
         * @description Turns the second factor on when the code matches the secret of the pending setup. Ends every other session of the owner and returns the recovery codes, once.
         */
        post: operations["confirmTotp"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/totp/disable": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Turn the second factor off
         * @description Needs the password and a code or a recovery code. Deletes the secret and the recovery codes.
         */
        post: operations["disableTotp"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/password": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Change the password
         * @description Needs the current password, and a code or a recovery code when the second factor is on. The current session stays, every other session of the owner ends, API tokens stay valid. An account without a password answers `conflict`.
         */
        post: operations["changePassword"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/delete": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Delete the account
         * @description Deletes the account of the owner with everything that belongs to it. An owner with a password sends it, plus a code or a recovery code when the second factor is on. An owner without one sends the email address of the account. The deletion is final and ends every session and API token.
         */
        post: operations["deleteAccount"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the lists of the owner
         * @description The lists of the owner, the newest first.
         */
        get: operations["listLists"];
        put?: never;
        /**
         * Create a list
         * @description Creates a list. It is not shared until the owner turns sharing on.
         */
        post: operations["createList"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /**
         * Get a list with its wishes
         * @description The list and its wishes, in the order of the list.
         */
        get: operations["getList"];
        put?: never;
        post?: never;
        /**
         * Delete a list
         * @description Deletes the list with its wishes. Every share link of it stops working.
         */
        delete: operations["deleteList"];
        options?: never;
        head?: never;
        /**
         * Change a list
         * @description Changes the fields that the body names. An empty `event_date` clears the date.
         */
        patch: operations["updateList"];
        trace?: never;
    };
    "/lists/{list_id}/share": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Set or rotate the share link
         * @description Gives the list a new share token. A token handed out before stops working.
         */
        post: operations["shareList"];
        /**
         * Turn the share link off
         * @description Removes the share token. The old link answers `not_found` from then on.
         */
        delete: operations["unshareList"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}/wishes": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Add a wish to a list
         * @description Adds a wish at the end of the list.
         */
        post: operations["createWish"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/wishes/{wish_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get a wish
         * @description One wish of the owner.
         */
        get: operations["getWish"];
        put?: never;
        post?: never;
        /**
         * Delete a wish
         * @description Deletes the wish.
         */
        delete: operations["deleteWish"];
        options?: never;
        head?: never;
        /**
         * Change a wish
         * @description Changes the fields that the body names. `clear_price` removes the price.
         */
        patch: operations["updateWish"];
        trace?: never;
    };
    "/wishes/{wish_id}/picture": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get the picture of a wish
         * @description The bytes of the picture of a wish of the owner. The answer carries an `ETag`, and a request with a matching `If-None-Match` gets `304`. A wish without a picture, a wish of another owner and a missing object give the same `404`.
         */
        get: operations["getWishPicture"];
        /**
         * Set the picture of a wish
         * @description Stores the body as the picture of the wish and replaces the one it had. The body is the raw file, not a form. Send it as `application/octet-stream` or as any `image/*` type. The server ignores the type of the request and decides from the bytes. Answers `503` with `pictures_off` when the server runs without an object store.
         */
        put: operations["setWishPicture"];
        post?: never;
        /**
         * Remove the picture of a wish
         * @description Removes the picture. A wish without a picture answers the same, so a repeated call is safe.
         */
        delete: operations["deleteWishPicture"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}/comments": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /**
         * List the comments on a list
         * @description The comments on the wishes of the list with their answers, the oldest first. At most 1000 comments; `truncated` is true when there are more.
         */
        get: operations["listComments"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/comments/{comment_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Delete a comment
         * @description Deletes the comment with its answers.
         */
        delete: operations["deleteComment"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/comments/{comment_id}/answers": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Answer a comment
         * @description Adds an answer that only the author of the comment reads. A comment holds at most 50 answers, then the answer is `answer_limit`.
         */
        post: operations["answerComment"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/wish-previews": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Read a product from a shop link
         * @description Fetches the page at the link and returns the title, the shop, the price and the currency
         *     that it publishes. The server also downloads the picture of the page and stores it for
         *     the owner. `image_id` names it, and `createWish` or `updateWish` attach it to a wish. The
         *     call creates no wish.
         *
         *     The server fetches public addresses on port 80 and 443 only, and it checks the address at
         *     the moment of the connection. A blocked address and a shop that cannot be reached give the
         *     same answer, `preview_failed`, so the call cannot probe the network of the server. A page
         *     without a picture, or with a picture that fails a check, gives `image_id: null`. A price
         *     that cannot be read gives `price_cents: null` and `currency: null`.
         *
         *     A picture that no wish uses is removed 24 hours after it was stored. An owner keeps at most
         *     20 such pictures: a new preview removes the oldest. Previews are limited per owner: past
         *     the limit the answer is `rate_limited`.
         */
        post: operations["previewWish"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/images/{image_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                image_id: components["parameters"]["ImageId"];
            };
            cookie?: never;
        };
        /**
         * Get a picture
         * @description The picture that a preview of the owner stored. The bytes of an ID never change, so the answer may be cached for a year.
         */
        get: operations["getImage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/tokens": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the API tokens
         * @description The tokens of the owner that are not revoked, the newest first. Never the token itself.
         */
        get: operations["listApiTokens"];
        put?: never;
        /**
         * Create an API token
         * @description Creates a token for the MCP endpoint. The answer holds the token, and no other call ever does. An owner has at most 20 tokens that are not revoked, past that the answer is `conflict`.
         */
        post: operations["createApiToken"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/tokens/{token_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                token_id: components["parameters"]["TokenId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Revoke an API token
         * @description The token stops working at once.
         */
        delete: operations["revokeApiToken"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/mcp/refusals": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the refused MCP calls
         * @description The newest 100 calls that the MCP endpoint refused for a valid token of the owner, the newest first. A call with a missing, unknown or revoked token has no owner and is not listed.
         */
        get: operations["listMcpRefusals"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
            };
            cookie?: never;
        };
        /**
         * Open a shared list
         * @description The list and its wishes with what is still available, and the reservations of the viewer, and the pledges of every guest. Mints the guest key on the first visit.
         */
        get: operations["getSharedList"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/reservation": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Reserve a wish
         * @description Takes a number of pieces of the wish. A second call of the same guest changes the first reservation. A closed list refuses.
         */
        put: operations["reserveWish"];
        post?: never;
        /**
         * Release a reservation
         * @description Gives back the reservation of this guest. Works on a closed list too. Another guest's reservation is never touched.
         */
        delete: operations["releaseWish"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/picture": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get the picture of a shared wish
         * @description The bytes of the picture of a wish on a shared list. It sets no cookie, reads no guest key and does not look at reservations, so a taken wish and a free wish give the same answer. A token that opens nothing, a wish of another list, an archived wish, a wish without a picture and a missing object all give the same `404`.
         */
        get: operations["getSharedWishPicture"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/images/{image_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                image_id: components["parameters"]["ImageId"];
            };
            cookie?: never;
        };
        /**
         * Get the picture of a wish
         * @description The picture of a wish on the shared list. A picture that no active wish of the list shows gives `not_found`. The bytes of an ID never change, so the answer may be cached for a year.
         */
        get: operations["getSharedImage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/pledge": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Pledge an amount for a wish
         * @description Adds the amount of the guest to the pledges of a wish with one piece and a price. A second call of the same guest replaces the amount and the name. The pledges of all guests may not exceed the price, or the answer is `not_available`. A wish with a reservation answers `has_reservation`, a wish that cannot take pledges answers `not_pledgeable`, and a closed list refuses. Lowering a pledge always works on an open list.
         */
        put: operations["pledgeWish"];
        post?: never;
        /**
         * Withdraw a pledge
         * @description Removes the pledge of this guest. Works on a closed list too. Another guest's pledge is never touched.
         */
        delete: operations["withdrawPledge"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/comments": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Comment on a wish
         * @description Adds a comment that only this guest and the owner of the list read. Mints the guest key like `reserveWish`. A closed list accepts comments. One guest has at most 50 comments on one wish, then the answer is `comment_limit`. A wish holds at most 200 comments of all guests, then the answer is `comment_limit` too.
         */
        post: operations["commentWish"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/comments/{comment_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Delete a comment
         * @description Deletes a comment of this guest with its answers. The comment of another guest is `not_found`.
         */
        delete: operations["deleteMyComment"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /**
         * @description The stable code of an error.
         * @enum {string}
         */
        ErrorCode: "unauthenticated" | "forbidden" | "origin_not_allowed" | "not_found" | "validation_failed" | "conflict" | "answer_limit" | "email_taken" | "signup_closed" | "list_closed" | "not_available" | "has_reservation" | "has_pledge" | "not_pledgeable" | "comment_limit" | "preview_failed" | "payload_too_large" | "rate_limited" | "pictures_off" | "totp_required" | "totp_invalid" | "totp_not_pending" | "totp_enabled" | "internal";
        SignupSettings: {
            /** @description Anyone may create an account with an email address and a password. */
            enabled: boolean;
        };
        OidcSettings: {
            enabled: boolean;
            /**
             * @description The name of the provider for the button. Empty when off.
             * @example Authentik
             */
            name: string;
        };
        /** @enum {string} */
        FieldErrorCode: "required" | "invalid_format" | "too_long" | "too_short" | "out_of_range" | "unsupported_type";
        FieldError: {
            field: string;
            code: components["schemas"]["FieldErrorCode"];
        };
        Problem: {
            /** @example about:blank */
            type: string;
            title: string;
            status: number;
            code: components["schemas"]["ErrorCode"];
            detail?: string;
            errors?: components["schemas"]["FieldError"][];
        };
        Credentials: {
            email: string;
            /** Format: password */
            password: string;
        };
        LoginRequest: {
            email: string;
            /** Format: password */
            password: string;
            /** @description The code of the authenticator app. Not together with `recovery_code`. */
            code?: string;
            /** @description A recovery code. Not together with `code`. */
            recovery_code?: string;
        };
        Owner: {
            /** Format: uuid */
            id: string;
            email: string;
            /** @description False for an owner who signs in only through the OpenID Connect provider. Such an owner cannot turn on a second factor. */
            has_password: boolean;
            /** @description Whether the owner has a second factor. */
            totp_enabled: boolean;
        };
        TotpSetup: {
            /** @description The secret in base32 without padding. */
            secret: string;
            /** @description The `otpauth://` URI of the secret, for a QR code. */
            uri: string;
        };
        TotpConfirm: {
            code: string;
        };
        TotpDisable: {
            /** Format: password */
            password: string;
            /** @description Not together with `recovery_code`. */
            code?: string;
            /** @description Not together with `code`. */
            recovery_code?: string;
        };
        PasswordChange: {
            /** Format: password */
            current_password: string;
            /** Format: password */
            new_password: string;
            /** @description Not together with `recovery_code`. */
            code?: string;
            /** @description Not together with `code`. */
            recovery_code?: string;
        };
        AccountDeletion: {
            /**
             * Format: password
             * @description Needed from an owner with a password.
             */
            password?: string;
            /** @description Not together with `recovery_code`. */
            code?: string;
            /** @description Not together with `code`. */
            recovery_code?: string;
            /** @description Needed from an owner without a password. */
            email?: string;
        };
        RecoveryCodes: {
            codes: string[];
        };
        ListCreate: {
            title: string;
            occasion?: string;
            /** Format: date */
            event_date?: string;
            greeting?: string;
        };
        ListUpdate: {
            title?: string;
            occasion?: string;
            /** @description A date `YYYY-MM-DD`, or an empty string to clear it. */
            event_date?: string;
            greeting?: string;
            reserve_open?: boolean;
            archived?: boolean;
        };
        List: {
            /** Format: uuid */
            id: string;
            title: string;
            occasion: string;
            /** Format: date */
            event_date: string | null;
            greeting: string;
            /** @description The token in the share link. `null` while sharing is off. */
            share_token: string | null;
            reserve_open: boolean;
            archived: boolean;
            wish_count: number;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            updated_at: string;
        };
        ListPage: {
            items: components["schemas"]["List"][];
        };
        ListDetail: {
            list: components["schemas"]["List"];
            wishes: components["schemas"]["Wish"][];
        };
        WishCreate: {
            title: string;
            description?: string;
            url?: string;
            shop?: string;
            /** Format: int64 */
            price_cents?: number;
            /** @default EUR */
            currency: string;
            /** @default 1 */
            priority: number;
            /** @default 1 */
            quantity: number;
            /**
             * Format: uuid
             * @description A picture that `previewWish` stored for the owner.
             */
            image_id?: string;
        };
        WishUpdate: {
            title?: string;
            description?: string;
            url?: string;
            shop?: string;
            /** Format: int64 */
            price_cents?: number;
            clear_price?: boolean;
            currency?: string;
            priority?: number;
            quantity?: number;
            archived?: boolean;
            /**
             * Format: uuid
             * @description A picture that `previewWish` stored for the owner.
             */
            image_id?: string;
            /** @description Removes the picture from the wish. */
            clear_image?: boolean;
        };
        WishPreviewInput: {
            url: string;
        };
        WishPreview: {
            /** @description The address of the page after the redirects. */
            url: string;
            title: string;
            shop: string;
            /** Format: int64 */
            price_cents: number | null;
            currency: string | null;
            /**
             * Format: uuid
             * @description The stored picture, or `null` when there is none.
             */
            image_id: string | null;
        };
        Wish: {
            /** Format: uuid */
            id: string;
            /** Format: uuid */
            list_id: string;
            title: string;
            description: string;
            url: string;
            shop: string;
            /** Format: int64 */
            price_cents: number | null;
            currency: string;
            priority: number;
            quantity: number;
            position: number;
            archived: boolean;
            /** Format: uuid */
            image_id: string | null;
            /** @description Whether the wish has an uploaded picture, which the picture operations serve. The object key is never sent. The picture that `previewWish` stored is `image_id`. A wish shows the uploaded picture first. */
            has_picture: boolean;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            updated_at: string;
        };
        /**
         * @description What a token may do. `read` reads lists and wishes, `write` also creates and changes them.
         * @enum {string}
         */
        ApiTokenScope: "read" | "write";
        ApiTokenCreate: {
            name: string;
            scope: components["schemas"]["ApiTokenScope"];
        };
        ApiToken: {
            /** Format: uuid */
            id: string;
            name: string;
            scope: components["schemas"]["ApiTokenScope"];
            /** Format: date-time */
            created_at: string;
            /**
             * Format: date-time
             * @description When the token was last used, at the precision of a minute. `null` while it was never used.
             */
            last_used_at: string | null;
        };
        ApiTokenCreated: {
            /** Format: uuid */
            id: string;
            name: string;
            scope: components["schemas"]["ApiTokenScope"];
            /** Format: date-time */
            created_at: string;
            /** @description The token for the `Authorization` header. It is shown here once. */
            token: string;
        };
        ApiTokenPage: {
            items: components["schemas"]["ApiToken"][];
        };
        McpRefusal: {
            /** Format: uuid */
            id: string;
            /**
             * Format: uuid
             * @description The token of the call, or `null` once it is deleted.
             */
            token_id: string | null;
            token_name: string;
            /** @description The name of the MCP tool. */
            tool: string;
            /**
             * @description Why the call was refused. `scope` is a write tool with a read token, `not_found` a list or wish that is not the owner's, `invalid_input` an argument that failed validation, `limit` a bound that was reached. A client tolerates other values.
             * @example scope
             */
            reason: string;
            /** Format: date-time */
            created_at: string;
        };
        McpRefusalPage: {
            items: components["schemas"]["McpRefusal"][];
        };
        SharedList: {
            title: string;
            occasion: string;
            /** Format: date */
            event_date: string | null;
            greeting: string;
            reserve_open: boolean;
            wishes: components["schemas"]["SharedWish"][];
        };
        SharedWish: {
            /** Format: uuid */
            id: string;
            title: string;
            description: string;
            url: string;
            shop: string;
            /** Format: int64 */
            price_cents: number | null;
            currency: string;
            priority: number;
            quantity: number;
            /** Format: uuid */
            image_id: string | null;
            /** @description How many pieces nobody has taken. */
            available: number;
            /** @description Whether the wish has a picture. It is the same for a taken and a free wish. */
            has_picture: boolean;
            /** @description The reservation of the viewer, or `null`. */
            mine: components["schemas"]["SharedMine"] | null;
            /**
             * Format: int64
             * @description The sum of the pledges of all guests, in the currency of the wish.
             */
            pledged_cents: number;
            /** @description The pledges of all guests, oldest first. Empty when there are none. */
            pledges: components["schemas"]["SharedPledge"][];
            /** @description The comments of the viewer on this wish with the answers to them, the oldest first. Nobody else's comment is here. */
            comments: components["schemas"]["SharedComment"][];
        };
        SharedPledge: {
            /** @description The name the guest gave, or an empty text. */
            name: string;
            /** Format: int64 */
            amount_cents: number;
            /** @description Whether the viewer made this pledge. */
            mine: boolean;
        };
        SharedMine: {
            quantity: number;
            state: components["schemas"]["ReservationState"];
            name: string;
        };
        /** @enum {string} */
        ReservationState: "reserved" | "bought";
        PledgeInput: {
            /** Format: int64 */
            amount_cents: number;
            name?: string;
        };
        ReservationInput: {
            /** @default 1 */
            quantity: number;
            state?: components["schemas"]["ReservationState"];
            name?: string;
        };
        CommentInput: {
            body: string;
            /** @description A name for this comment. The owner of the list reads it. */
            name?: string;
        };
        AnswerInput: {
            body: string;
        };
        Answer: {
            /** Format: uuid */
            id: string;
            body: string;
            /** Format: date-time */
            created_at: string;
        };
        Comment: {
            /** Format: uuid */
            id: string;
            /** Format: uuid */
            wish_id: string;
            /** @description The name typed for this comment. Empty when none was typed. */
            name: string;
            body: string;
            /** Format: date-time */
            created_at: string;
            answers: components["schemas"]["Answer"][];
        };
        CommentPage: {
            items: components["schemas"]["Comment"][];
            /** @description True when the list holds more comments than `items`. The newest ones are left out. */
            truncated: boolean;
        };
        SharedComment: {
            /** Format: uuid */
            id: string;
            name: string;
            body: string;
            /** Format: date-time */
            created_at: string;
            answers: components["schemas"]["Answer"][];
        };
    };
    responses: {
        /** @description The picture. The type is one of `image/jpeg`, `image/png`, `image/gif` and `image/webp`. */
        Picture: {
            headers: {
                /** @description A tag derived from the object key. It changes when the picture is replaced. */
                ETag?: string;
                /** @description Always `private, no-cache`, so a client asks again. */
                "Cache-Control"?: string;
                [name: string]: unknown;
            };
            content: {
                "image/*": string;
            };
        };
        /** @description The picture is the one the client holds. */
        PictureNotModified: {
            headers: {
                ETag?: string;
                "Cache-Control"?: string;
                [name: string]: unknown;
            };
            content?: never;
        };
        /** @description An error. The `code` is stable. */
        Problem: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                /**
                 * @example {
                 *       "type": "about:blank",
                 *       "title": "The resource does not exist",
                 *       "status": 404,
                 *       "code": "not_found"
                 *     }
                 */
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: {
        ListId: string;
        WishId: string;
        CommentId: string;
        ImageId: string;
        TokenId: string;
        /** @description The share token of a list. */
        ShareToken: string;
        /** @description The `ETag` of a picture the client holds. */
        IfNoneMatch: string;
    };
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    getSignupSettings: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The settings. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "enabled": false
                     *     }
                     */
                    "application/json": components["schemas"]["SignupSettings"];
                };
            };
        };
    };
    signup: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The email address and the password of the new account. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "email": "ada@example.com",
                 *       "password": "correct horse battery"
                 *     }
                 */
                "application/json": components["schemas"]["Credentials"];
            };
        };
        responses: {
            /** @description The new owner. The cookies of the session are set. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Owner"];
                };
            };
            400: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    login: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The email address and the password of the account, and the code of the second factor. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "email": "ada@example.com",
                 *       "password": "correct horse battery"
                 *     }
                 */
                "application/json": components["schemas"]["LoginRequest"];
            };
        };
        responses: {
            /** @description The owner. The cookies of the session are set. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Owner"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    getOidcSettings: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The settings. The name is empty when OpenID Connect is off. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OidcSettings"];
                };
            };
        };
    };
    startOidcLogin: {
        parameters: {
            query?: {
                /** @description The language the browser returns to. Any other value means `en-US`. */
                locale?: "de-DE" | "en-US";
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Redirect to the authorization URL of the provider. */
            303: {
                headers: {
                    /** @description The authorization URL. */
                    Location?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    finishOidcLogin: {
        parameters: {
            query?: {
                /** @description The authorization code. */
                code?: string;
                /** @description The state of the flow. */
                state?: string;
                /** @description The error of the provider, when the sign-in did not work there. */
                error?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Redirect into the app. */
            303: {
                headers: {
                    /** @description The page of the app. */
                    Location?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    logout: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The session is over. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
        };
    };
    getMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The owner. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Owner"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    startTotpSetup: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The secret, shown only now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TotpSetup"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    confirmTotp: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description A code from the authenticator app. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "code": "123456"
                 *     }
                 */
                "application/json": components["schemas"]["TotpConfirm"];
            };
        };
        responses: {
            /** @description The recovery codes, shown only now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RecoveryCodes"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    disableTotp: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The password and a code or a recovery code. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "password": "correct horse battery",
                 *       "code": "123456"
                 *     }
                 */
                "application/json": components["schemas"]["TotpDisable"];
            };
        };
        responses: {
            /** @description The second factor is off. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    changePassword: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The current password, the new one and, with the second factor on, a code or a recovery code. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "current_password": "correct horse battery",
                 *       "new_password": "staple battery horse"
                 *     }
                 */
                "application/json": components["schemas"]["PasswordChange"];
            };
        };
        responses: {
            /** @description The password is changed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    deleteAccount: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The confirmation of the deletion. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "password": "correct horse battery"
                 *     }
                 */
                "application/json": components["schemas"]["AccountDeletion"];
            };
        };
        responses: {
            /** @description The account is deleted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    listLists: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The lists. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ListPage"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    createList: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The fields of the new list. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Birthday",
                 *       "occasion": "30th birthday",
                 *       "event_date": "2027-03-14"
                 *     }
                 */
                "application/json": components["schemas"]["ListCreate"];
            };
        };
        responses: {
            /** @description The new list. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
        };
    };
    getList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list and its wishes. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ListDetail"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    deleteList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list is gone. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    updateList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /** @description The fields to change. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "reserve_open": false
                 *     }
                 */
                "application/json": components["schemas"]["ListUpdate"];
            };
        };
        responses: {
            /** @description The changed list. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    shareList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list with its new share token. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    unshareList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list without a share token. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    createWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /** @description The fields of the new wish. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Headphones",
                 *       "price_cents": 12900,
                 *       "quantity": 1
                 *     }
                 */
                "application/json": components["schemas"]["WishCreate"];
            };
        };
        responses: {
            /** @description The new wish. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    getWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    deleteWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish is gone. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    updateWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The fields to change. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Better headphones"
                 *     }
                 */
                "application/json": components["schemas"]["WishUpdate"];
            };
        };
        responses: {
            /** @description The changed wish. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    getWishPicture: {
        parameters: {
            query?: never;
            header?: {
                /** @description The `ETag` of a picture the client holds. */
                "If-None-Match"?: components["parameters"]["IfNoneMatch"];
            };
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Picture"];
            304: components["responses"]["PictureNotModified"];
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    setWishPicture: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The picture, at most 5 MiB. */
        requestBody: {
            content: {
                "application/octet-stream": string;
            };
        };
        responses: {
            /** @description The wish with its new picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            /** @description The file is no accepted picture. The field `picture` says why. `required` is an empty body, `unsupported_type` a type that is not accepted, `invalid_format` a file that cannot be read, `out_of_range` a side over 6000 pixels or more than 24,000,000 pixels in all. A body over 5 MiB answers `413` instead. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    deleteWishPicture: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish without a picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    listComments: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The comments. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CommentPage"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    deleteComment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The comment is gone. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    answerComment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        /** @description The text of the answer. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "body": "Blue, please."
                 *     }
                 */
                "application/json": components["schemas"]["AnswerInput"];
            };
        };
        responses: {
            /** @description The new answer. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Answer"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    previewWish: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The link of the product page. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "url": "https://shop.example/products/headphones"
                 *     }
                 */
                "application/json": components["schemas"]["WishPreviewInput"];
            };
        };
        responses: {
            /** @description What the page publishes. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WishPreview"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    getImage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                image_id: components["parameters"]["ImageId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/*": string;
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    listApiTokens: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The tokens. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ApiTokenPage"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    createApiToken: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The name and the scope of the new token. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "name": "Notes agent",
                 *       "scope": "read"
                 *     }
                 */
                "application/json": components["schemas"]["ApiTokenCreate"];
            };
        };
        responses: {
            /** @description The new token, with its secret. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ApiTokenCreated"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    revokeApiToken: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                token_id: components["parameters"]["TokenId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The token is revoked. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    listMcpRefusals: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The refused calls. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["McpRefusalPage"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    getSharedList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The shared list. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedList"];
                };
            };
            404: components["responses"]["Problem"];
        };
    };
    reserveWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description How many pieces to take and in which state, with an optional name. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "quantity": 1,
                 *       "state": "reserved",
                 *       "name": "Grandma"
                 *     }
                 */
                "application/json": components["schemas"]["ReservationInput"];
            };
        };
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            400: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    releaseWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    getSharedWishPicture: {
        parameters: {
            query?: never;
            header?: {
                /** @description The `ETag` of a picture the client holds. */
                "If-None-Match"?: components["parameters"]["IfNoneMatch"];
            };
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Picture"];
            304: components["responses"]["PictureNotModified"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    getSharedImage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                image_id: components["parameters"]["ImageId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/*": string;
                };
            };
            404: components["responses"]["Problem"];
        };
    };
    pledgeWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The amount in whole cents, with an optional name that other guests see. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "amount_cents": 2000,
                 *       "name": "Anna"
                 *     }
                 */
                "application/json": components["schemas"]["PledgeInput"];
            };
        };
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            400: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    withdrawPledge: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    commentWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The text of the comment, with an optional name that the owner reads. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "body": "Does it come in blue?",
                 *       "name": "Grandma"
                 *     }
                 */
                "application/json": components["schemas"]["CommentInput"];
            };
        };
        responses: {
            /** @description The wish as the guest sees it now. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            400: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    deleteMyComment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
}
