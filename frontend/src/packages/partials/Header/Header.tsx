
import { useState } from "react";
import { Utensils, Search, X, LogOut } from "lucide-react";
import Button from "../../components/Button";
import Modal from "../../components/Modal";
import { useRole, usePermission } from "../../rbac";

interface HeaderProps {
  onSearch?: (value: string) => void;
  onLogout?: () => void;
}

const ROLE_LABELS: Record<string, string> = {
  admin: "Admin",
  student: "Student",
};

const Header = ({ onSearch, onLogout }: HeaderProps) => {
  const [isSearchOpen, setIsSearchOpen] = useState(false);
  const [searchText, setSearchText] = useState("");
  const [isConfirmOpen, setIsConfirmOpen] = useState(false);

  const role = useRole();
  const canSearch = usePermission("menu:search");

  const handleSearch = (value: string) => {
    setSearchText(value);
    onSearch?.(value);
  };

  const closeSearch = () => {
    setIsSearchOpen(false);
    handleSearch("");
  };

  const handleConfirmLogout = () => {
    setIsConfirmOpen(false);
    onLogout?.();
  };

  return (
    <header className="header">
      <div className="header-logo">
        <Utensils size={26} />
        <h2>Canteen Menu</h2>
      </div>

      <nav className="header-nav">
        <span>Home</span>
      </nav>

      <div className="header-actions">
        {isSearchOpen && canSearch && (
          <input
            type="text"
            placeholder="Search food..."
            value={searchText}
            onChange={(event) => handleSearch(event.target.value)}
            autoFocus
          />
        )}

        {canSearch && (
          <button
            type="button"
            aria-label={isSearchOpen ? "Close search" : "Search"}
            onClick={() =>
              isSearchOpen ? closeSearch() : setIsSearchOpen(true)
            }
          >
            {isSearchOpen ? <X size={20} /> : <Search size={20} />}
          </button>
        )}

        {role && (
          <span className="header-role-badge" data-role={role}>
            {ROLE_LABELS[role] ?? role}
          </span>
        )}

        {onLogout && (
          <Button variant="secondary" onClick={() => setIsConfirmOpen(true)}>
            <LogOut size={16} />
            Logout
          </Button>
        )}
      </div>

      <Modal
        isOpen={isConfirmOpen}
        onClose={() => setIsConfirmOpen(false)}
        title="Confirm Logout"
      >
        <div className="logout-confirm">
          <p>Are you sure you want to logout?</p>
          <div className="form-actions">
            <Button variant="secondary" onClick={() => setIsConfirmOpen(false)}>
              Cancel
            </Button>
            <Button variant="danger" onClick={handleConfirmLogout}>
              <LogOut size={15} />
              Confirm
            </Button>
          </div>
        </div>
      </Modal>
    </header>
  );
};

export default Header;
