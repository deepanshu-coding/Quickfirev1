package com.enalisis.quickfire.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

// Brand palette lifted straight from the EnaLisis logo: black background,
// Delta blue square, white serif wordmark.
object Brand {
    val Black = Color(0xFF0A0A0A)
    val Surface = Color(0xFF141414)
    val SurfaceAlt = Color(0xFF1C1C1C)
    val Border = Color(0xFF2A2A2A)

    val Blue = Color(0xFF0F62FE)
    val BlueBright = Color(0xFF3D8BFF)

    val Green = Color(0xFF1C9A4B)
    val GreenBright = Color(0xFF22B357)
    val Red = Color(0xFFD92D3A)
    val RedBright = Color(0xFFEF4452)

    val TextPrimary = Color(0xFFF4F4F4)
    val TextDim = Color(0xFF9A9A9A)
}

private val QuickFireDark = darkColorScheme(
    primary = Brand.BlueBright,
    onPrimary = Brand.Black,
    primaryContainer = Brand.Blue,
    onPrimaryContainer = Brand.TextPrimary,
    secondary = Brand.TextDim,
    onSecondary = Brand.Black,
    background = Brand.Black,
    onBackground = Brand.TextPrimary,
    surface = Brand.Surface,
    onSurface = Brand.TextPrimary,
    surfaceVariant = Brand.SurfaceAlt,
    onSurfaceVariant = Brand.TextDim,
    outline = Brand.Border,
    error = Brand.RedBright,
    onError = Brand.Black
)

private val QuickFireShapes = Shapes(
    extraSmall = RoundedCornerShape(6.dp),
    small = RoundedCornerShape(8.dp),
    medium = RoundedCornerShape(10.dp),
    large = RoundedCornerShape(12.dp),
    extraLarge = RoundedCornerShape(16.dp)
)

private val QuickFireTypography = Typography(
    headlineMedium = TextStyle(fontWeight = FontWeight.Bold, fontSize = 26.sp, lineHeight = 32.sp),
    titleLarge = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 20.sp, lineHeight = 26.sp),
    titleMedium = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 15.sp, lineHeight = 20.sp),
    titleSmall = TextStyle(fontWeight = FontWeight.Medium, fontSize = 12.sp, lineHeight = 16.sp),
    bodyLarge = TextStyle(fontWeight = FontWeight.Normal, fontSize = 16.sp, lineHeight = 22.sp),
    bodyMedium = TextStyle(fontWeight = FontWeight.Normal, fontSize = 14.sp, lineHeight = 20.sp),
    bodySmall = TextStyle(fontWeight = FontWeight.Normal, fontSize = 12.sp, lineHeight = 16.sp),
    labelLarge = TextStyle(fontWeight = FontWeight.Bold, fontSize = 18.sp, lineHeight = 22.sp),
    labelMedium = TextStyle(fontWeight = FontWeight.Medium, fontSize = 12.sp, lineHeight = 16.sp),
    labelSmall = TextStyle(fontWeight = FontWeight.Medium, fontSize = 11.sp, lineHeight = 14.sp)
)

@Composable
fun QuickFireTheme(
    darkTheme: Boolean = isSystemInDarkTheme(),
    content: @Composable () -> Unit
) {
    MaterialTheme(
        colorScheme = QuickFireDark,
        shapes = QuickFireShapes,
        typography = QuickFireTypography,
        content = content
    )
}
