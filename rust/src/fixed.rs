//! Fixed-point filters for MCUs without FPU. See `specs/filters.md`.
//!
//! Samples are `i32` in a caller-chosen unit (for example mK). No floating point is used.

use crate::errors::{require, ConfigError};
use crate::filters::Window;
use crate::model::ticks_diff;

/// Integer EMA.
pub struct EmaFixed {
    alpha_q15: i64,
    s: Option<i64>,
}

impl EmaFixed {
    /// `alpha_q15` is alpha in Q15, `1..=32768`.
    pub fn new(alpha_q15: i32) -> Result<Self, ConfigError> {
        require(
            (1..=32768).contains(&alpha_q15),
            "alpha_q15 must be in 1..=32768",
        )?;
        Ok(Self {
            alpha_q15: alpha_q15.into(),
            s: None,
        })
    }

    /// Consume one sample and return the output.
    pub fn update(&mut self, x: i32, _t_ms: u32) -> i32 {
        let xs = i64::from(x) << 15;
        let s = match self.s {
            Some(s) => s + ((self.alpha_q15 * (xs - s)) >> 15),
            None => xs,
        };
        self.s = Some(s);
        ((s + 16384) >> 15) as i32
    }

    /// Return to the initial state.
    pub fn reset(&mut self) {
        self.s = None;
    }
}

/// Integer mean of the last `n` samples, halves rounded up.
pub struct MeanFixed<const CAP: usize> {
    w: Window<i32, CAP>,
}

impl<const CAP: usize> MeanFixed<CAP> {
    /// `n` is the window size, `1..=CAP`.
    pub fn new(n: usize) -> Result<Self, ConfigError> {
        Ok(Self { w: Window::new(n)? })
    }

    /// Consume one sample and return the output.
    pub fn update(&mut self, x: i32, _t_ms: u32) -> i32 {
        self.w.push(x);
        let items = self.w.items();
        let sum: i64 = items.iter().map(|&v| i64::from(v)).sum();
        let c = items.len() as i64;
        (2 * sum + c).div_euclid(2 * c) as i32
    }

    /// Return to the initial state.
    pub fn reset(&mut self) {
        self.w.clear();
    }
}

/// Integer median of the last `n` samples; an even count rounds the middle mean half up.
pub struct MedianFixed<const CAP: usize> {
    w: Window<i32, CAP>,
}

impl<const CAP: usize> MedianFixed<CAP> {
    /// `n` is the window size, `1..=CAP`.
    pub fn new(n: usize) -> Result<Self, ConfigError> {
        Ok(Self { w: Window::new(n)? })
    }

    /// Consume one sample and return the output.
    pub fn update(&mut self, x: i32, _t_ms: u32) -> i32 {
        self.w.push(x);
        let mut buf = [0; CAP];
        let s = self.w.sorted(&mut buf);
        let c = s.len();
        if c % 2 == 1 {
            s[c / 2]
        } else {
            (i64::from(s[c / 2 - 1]) + i64::from(s[c / 2]) + 1).div_euclid(2) as i32
        }
    }

    /// Return to the initial state.
    pub fn reset(&mut self) {
        self.w.clear();
    }
}

/// Integer rate limiter.
pub struct RateLimiterFixed {
    max_rate: i32,
    last: Option<(i32, u32)>,
}

impl RateLimiterFixed {
    /// `max_rate` is in sample units per second, `>= 0`.
    pub fn new(max_rate: i32) -> Result<Self, ConfigError> {
        require(max_rate >= 0, "max_rate must be >= 0")?;
        Ok(Self {
            max_rate,
            last: None,
        })
    }

    /// Consume one sample and return the output.
    pub fn update(&mut self, x: i32, t_ms: u32) -> i32 {
        let y = match self.last {
            None => x,
            Some((y, t)) => {
                let limit = i64::from(self.max_rate) * i64::from(ticks_diff(t_ms, t).max(0)) / 1000;
                let d = (i64::from(x) - i64::from(y)).clamp(-limit, limit);
                (i64::from(y) + d) as i32
            }
        };
        self.last = Some((y, t_ms));
        y
    }

    /// Return to the initial state.
    pub fn reset(&mut self) {
        self.last = None;
    }
}

/// Integer deadband.
pub struct DeadbandFixed {
    width: i32,
    y: Option<i32>,
}

impl DeadbandFixed {
    /// `width` is `>= 0`.
    pub fn new(width: i32) -> Result<Self, ConfigError> {
        require(width >= 0, "width must be >= 0")?;
        Ok(Self { width, y: None })
    }

    /// Consume one sample and return the output.
    pub fn update(&mut self, x: i32, _t_ms: u32) -> i32 {
        let y = match self.y {
            Some(y) if (i64::from(x) - i64::from(y)).abs() <= i64::from(self.width) => y,
            _ => x,
        };
        self.y = Some(y);
        y
    }

    /// Return to the initial state.
    pub fn reset(&mut self) {
        self.y = None;
    }
}
