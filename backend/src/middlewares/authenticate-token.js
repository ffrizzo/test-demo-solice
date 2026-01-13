const jwt = require("jsonwebtoken");
const { ApiError } = require("../utils");
const { env } = require("../config");

const authenticateToken = (req, res, next) => {
  // Check for Bearer token in Authorization header (for service-to-service calls)
  const authHeader = req.headers["authorization"];
  if (authHeader && authHeader.startsWith("Bearer ")) {
    const accessToken = authHeader.substring(7); // Remove "Bearer " prefix

    jwt.verify(accessToken, env.JWT_ACCESS_TOKEN_SECRET, (err, user) => {
      if (err) {
        throw new ApiError(
          401,
          "Unauthorized. Please provide valid access token."
        );
      }

      req.user = user;
      // For Bearer token auth, refresh token is not needed
      next();
    });
    return;
  }

  // Fallback to cookie-based authentication (for browser clients)
  const accessToken = req.cookies.accessToken;
  const refreshToken = req.cookies.refreshToken;

  if (!accessToken || !refreshToken) {
    throw new ApiError(401, "Unauthorized. Please provide valid tokens.");
  }

  jwt.verify(accessToken, env.JWT_ACCESS_TOKEN_SECRET, (err, user) => {
    if (err) {
      throw new ApiError(
        401,
        "Unauthorized. Please provide valid access token."
      );
    }

    jwt.verify(
      refreshToken,
      env.JWT_REFRESH_TOKEN_SECRET,
      (err, refreshToken) => {
        if (err) {
          throw new ApiError(
            401,
            "Unauthorized. Please provide valid refresh token."
          );
        }

        req.user = user;
        req.refreshToken = refreshToken;
        next();
      }
    );
  });
};

module.exports = { authenticateToken };
